package home

import (
	"net/http"

	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	home_templ "github.com/nedpranson/the-christmas-breach/templates/home"
)

func Home(w http.ResponseWriter, r *http.Request) {
	art := hiddenArt

	if u := user.FromContext(r.Context()); u != nil {
		for i := range art {
			if u.IsLevelCompleted(i + 1) {
				art[i] = revealedArt[i]
			}
		}
	}

	view.Render(w, home_templ.Home(home_templ.HomeProps{
		Art: art,
	}), r.Context())
}
