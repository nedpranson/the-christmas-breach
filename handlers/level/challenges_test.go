package level

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nedpranson/the-christmas-breach/core/user"
)

func TestReindeerGate(t *testing.T) {
	u := &user.User{Seed: 42}
	r := httptest.NewRequest(http.MethodGet, "/level/2/portal", nil)
	r = r.WithContext(user.WithUser(r.Context(), u))
	w := httptest.NewRecorder()

	ReindeerGate(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusForbidden)
	}
	if got, want := w.Header().Get("X-Reindeer-Password"), u.GenerateLevelPassword(2); got != want {
		t.Fatalf("got password header %q, want %q", got, want)
	}
}

func TestTelemetry(t *testing.T) {
	u := &user.User{Seed: 42}

	t.Run("GET rejects standard requests", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/level/3/telemetry", nil)
		r = r.WithContext(user.WithUser(r.Context(), u))
		w := httptest.NewRecorder()

		Telemetry(w, r)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("got status %d, want %d", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("OPTIONS exposes the level password", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodOptions, "/level/3/telemetry", nil)
		r = r.WithContext(user.WithUser(r.Context(), u))
		w := httptest.NewRecorder()

		Telemetry(w, r)

		if w.Code != http.StatusOK {
			t.Fatalf("got status %d, want %d", w.Code, http.StatusOK)
		}
		if got, want := w.Header().Get("X-Sleigh-Telemetry"), u.GenerateLevelPassword(3); got != want {
			t.Fatalf("got telemetry header %q, want %q", got, want)
		}
	})

	t.Run("unsupported methods are rejected", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/level/3/telemetry", nil)
		r = r.WithContext(user.WithUser(r.Context(), u))
		w := httptest.NewRecorder()

		Telemetry(w, r)

		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("got status %d, want %d", w.Code, http.StatusMethodNotAllowed)
		}
	})
}

func TestTelemetryGETHasProtocolClue(t *testing.T) {
	u := &user.User{Seed: 42}
	r := httptest.NewRequest(http.MethodGet, "/level/3/telemetry", nil)
	r = r.WithContext(user.WithUser(r.Context(), u))
	w := httptest.NewRecorder()

	Telemetry(w, r)

	if !strings.Contains(w.Body.String(), "<!-- Try OPTIONS to query the sleigh telemetry protocol. -->") {
		t.Fatal("telemetry response is missing the protocol clue")
	}
}
