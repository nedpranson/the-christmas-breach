package challange

import (
	"net/http"

	"github.com/nedpranson/the-christmas-breach/core/util/view"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
)

func Serve03(w http.ResponseWriter, r *http.Request, pass string) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("<!-- Try OPTIONS to query the sleigh telemetry protocol. -->"))
	case http.MethodOptions:
		w.Header().Set("X-Sleigh-Telemetry", pass)
		w.WriteHeader(http.StatusOK)
	default:
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
	}
}
