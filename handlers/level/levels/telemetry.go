package levels

import (
	"net/http"

	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
)

func Telemetry(w http.ResponseWriter, r *http.Request) {
	u := user.FromContext(r.Context())
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("<!-- Try OPTIONS to query the sleigh telemetry protocol. -->"))
	case http.MethodOptions:
		id := LevelFromContext(r.Context())
		w.Header().Set("X-Sleigh-Telemetry", u.GenerateLevelPassword(id))
		w.WriteHeader(http.StatusOK)
	default:
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
	}
}
