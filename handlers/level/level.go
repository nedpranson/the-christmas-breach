package level

import (
	"crypto/subtle"
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
	level_templ "github.com/nedpranson/the-christmas-breach/templates/level"
)

func Level(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id")) 
	if err != nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	if id < 1 || id > 10 {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	u := user.FromContext(r.Context())
	if u == nil {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: stories[id - 1],
		}), r.Context())
	}

	pass := u.GenerateLevelPassword(uint8(id))

	http.SetCookie(w, &http.Cookie{
		Name: "santas_secret_cookie",
		Value: pass,
		HttpOnly: true,
		Secure: false, // tood: enable later
		SameSite: http.SameSiteLaxMode,
	})

	view.Render(w, level_templ.Level(level_templ.LevelProps{
		Stage: id,
		Story: stories[id - 1],
	}), r.Context())
}


func LevelPost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id")) 
	if err != nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	if id < 1 || id > 10 {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	u := user.FromContext(r.Context())
	if u == nil {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: stories[id - 1],
		}), r.Context())
	}

	pass := u.GenerateLevelPassword(uint8(id))

	http.SetCookie(w, &http.Cookie{
		Name: "santas_secret_cookie",
		Value: pass,
		HttpOnly: true,
		Secure: false, // tood: enable later
		SameSite: http.SameSiteLaxMode,
	})

	if subtle.ConstantTimeCompare([]byte(pass), []byte(r.FormValue("answer"))) == 0 {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: stories[id - 1],
		}), r.Context())
		return
	}

	view.Render(w, level_templ.Level(level_templ.LevelProps{
		Stage: id,
		Story: stories[id - 1],
	}), r.Context())
}
