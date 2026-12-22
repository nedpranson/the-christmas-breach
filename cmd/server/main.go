package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_auth "github.com/nedpranson/the-christmas-breach/core/auth"
	"github.com/nedpranson/the-christmas-breach/core/db"
	core_level "github.com/nedpranson/the-christmas-breach/core/level"
	"github.com/nedpranson/the-christmas-breach/core/middleware"
	"github.com/nedpranson/the-christmas-breach/core/public"
	"github.com/nedpranson/the-christmas-breach/core/settings"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	"github.com/nedpranson/the-christmas-breach/handlers/about"
	"github.com/nedpranson/the-christmas-breach/handlers/auth"
	"github.com/nedpranson/the-christmas-breach/handlers/home"
	"github.com/nedpranson/the-christmas-breach/handlers/level"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
)

func main() {
	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	if len(os.Args) == 2 && os.Args[1] == "--healthcheck" {
		return healthcheck()
	}

	conn, err := db.Open()
	if err != nil {
		slog.Error("db::Open failed", "err", err)
		return 1
	}
	defer conn.Close()

	if err := db.Migrate(conn); err != nil {
		slog.Error("db::Migrate failed", "err", err)
		return 1
	}

	db.Init(conn)

	mux := http.NewServeMux()
	mux.Handle("/", public.NewFileServer())

	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		if !isLocal(r) {
			view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		start := time.Now()
		if err := conn.PingContext(ctx); err != nil {
			slog.Error("db::PingContext failed", "err", err)
			http.Error(w, "ping failed", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(time.Since(start).String() + "\n"))
	})

	mux.HandleFunc("GET /{$}", home.Home)
	mux.HandleFunc("GET /about", about.About)
	mux.HandleFunc("GET /log-in", auth.LogIn)
	mux.HandleFunc("GET /sign-up", auth.SignUp)
	mux.HandleFunc("GET /level/{id}", level.Level)

	mux.HandleFunc("POST /log-in", auth.LogInPost)
	mux.HandleFunc("POST /sign-up", auth.SignUpPost)
	mux.HandleFunc("POST /log-out", auth.LogOutPost)
	mux.HandleFunc("POST /level/{id}", level.LevelPost)

	core_level.RegisterChallenges(mux)

	var handler http.Handler = core_auth.LoadUserMiddleware(mux)
	if settings.TrustForwardedIP {
		handler = middleware.TrustForwardedIP(handler)
	}

	srv := &http.Server{
		Addr:    settings.HTTPAddr,
		Handler: handler,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()

		for {
			if err := core_auth.CleanupSessions(ctx); err != nil && !errors.Is(err, context.Canceled) {
				slog.Error("auth::CleanupSessions failed", "err", err)
			}

			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != http.ErrServerClosed {
			slog.Error("http::ListenAndServe failed", "err", err)
			return 1
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := srv.Shutdown(shutdownCtx)
		cancel()

		if err != nil {
			slog.Error("http::Shutdown failed", "err", err)
			return 1
		}
	}

	return 0
}

func healthcheck() int {
	_, port, err := net.SplitHostPort(settings.HTTPAddr)
	if err != nil {
		return 1
	}
	addr := net.JoinHostPort("127.0.0.1", port)
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + addr + "/ping")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func isLocal(r *http.Request) bool {
	// The healthcheck connects directly; reject forwarded requests before middleware can rewrite RemoteAddr.
	if r.Header.Get("X-Forwarded-For") != "" {
		return false
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
