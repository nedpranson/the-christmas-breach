package level

import (
	"net/http"

	"github.com/nedpranson/the-christmas-breach/core/user"
)

func ReindeerGate(w http.ResponseWriter, r *http.Request) {
	u := user.FromContext(r.Context())
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	w.Header().Set("X-Reindeer-Password", u.GenerateLevelPassword(2))
	http.Error(w, "Forbidden", http.StatusForbidden)
}

func Telemetry(w http.ResponseWriter, r *http.Request) {
	u := user.FromContext(r.Context())
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	w.Header().Set("Allow", "GET, OPTIONS")
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("<!-- Try OPTIONS to query the sleigh telemetry protocol. -->"))
	case http.MethodOptions:
		w.Header().Set("X-Sleigh-Telemetry", u.GenerateLevelPassword(3))
		w.WriteHeader(http.StatusOK)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
