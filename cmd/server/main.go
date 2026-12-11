package main

import (
	"context"
	"errors"
	"log/slog"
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
	"github.com/nedpranson/the-christmas-breach/handlers/auth"
	"github.com/nedpranson/the-christmas-breach/handlers/home"
	"github.com/nedpranson/the-christmas-breach/handlers/level"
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

	mux.HandleFunc("GET /{$}", home.Home)
	mux.HandleFunc("GET /log-in", auth.LogIn)
	mux.HandleFunc("GET /sign-up", auth.SignUp)
	mux.HandleFunc("GET /level/{id}", level.Level)

	mux.HandleFunc("POST /log-in", auth.LogInPost)
	mux.HandleFunc("POST /sign-up", auth.SignUpPost)
	mux.HandleFunc("POST /log-out", auth.LogOutPost)
	mux.HandleFunc("POST /level/{id}", level.LevelPost)

	core_level.RegisterChallenges(mux)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: middleware.LimitBody(1 << 10)(core_auth.LoadUserMiddleware(mux)),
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
