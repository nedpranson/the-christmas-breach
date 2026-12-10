package level

import (
	"net/http"
	"strconv"

	levelhandlers "github.com/nedpranson/the-christmas-breach/handlers/level/levels"
)

func RegisterRoutes(mux *http.ServeMux) {
	for id, lvl := range levels {
		if lvl.asset == nil {
			continue
		}

		pattern := "/level/" + strconv.Itoa(id) + "/" + lvl.asset.name
		if lvl.asset.method != "" {
			pattern = lvl.asset.method + " " + pattern
		}

		mux.HandleFunc(pattern, withLevel(id, lvl.asset.handler))
	}
}

func withLevel(id int, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r.WithContext(levelhandlers.WithLevel(r.Context(), id)))
	}
}
