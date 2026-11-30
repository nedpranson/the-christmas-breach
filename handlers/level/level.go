package level

import (
	"fmt"
	"log/slog"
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

	fmt.Println(u.IsLevelCompleted(id))

	pass := u.GenerateLevelPassword(id)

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

	anwser := r.FormValue("answer")
	story := stories[id - 1]

	u := user.FromContext(r.Context())
	if u == nil {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: story,
		}), r.Context())
		return
	}

	err = u.SolveLevel(r.Context(), id, anwser)

	if err == user.ErrInvalidLevelPassword {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: story,
			Feedback: fmt.Sprintf("That's not the right answer. If you're stuck, %s", hints[id - 1]),
		}), r.Context())
		return
	}

	if err != nil {
		slog.Error("user::SolveLevel failed", "err", err, "user", u)
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: story,
			Error: "Something broke on our end. Please try again later.",
		}), r.Context())
		return
	}

	view.Render(w, level_templ.Level(level_templ.LevelProps{
		Stage: id,
		Story: story,
		Feedback: "That’s the right answer! You’ve peeled back another layer of the attackers’ defenses. [Continue to Layer Two](/level/2)",
	}), r.Context())
}
