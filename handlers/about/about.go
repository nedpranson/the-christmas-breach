package about

import (
	"net/http"

	"github.com/nedpranson/the-christmas-breach/core/util/view"
	about_templ "github.com/nedpranson/the-christmas-breach/templates/about"
)

func About(w http.ResponseWriter, r *http.Request) {
	view.Render(w, about_templ.About(), r.Context())
}
