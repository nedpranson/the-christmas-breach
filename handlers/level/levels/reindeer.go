package levels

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

	id := LevelFromContext(r.Context())
	w.Header().Set("X-Reindeer-Password", u.GenerateLevelPassword(id))
	http.Error(w, "Forbidden", http.StatusForbidden)
}
