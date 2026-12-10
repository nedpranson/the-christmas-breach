package level

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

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

	lvl, ok := levels[id]
	if !ok {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	u := user.FromContext(r.Context())
	if u == nil {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: lvl.story,
		}), r.Context())
		return
	}

	if lvl.prep != nil {
		lvl.prep(w, r, u.GenerateLevelPassword(id))
	}

	view.Render(w, level_templ.Level(level_templ.LevelProps{
		Stage: id,
		Story: lvl.story,
	}), r.Context())
}

func LevelPost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	lvl, ok := levels[id]
	if !ok {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	answer := strings.TrimSpace(r.FormValue("answer"))

	u := user.FromContext(r.Context())
	if u == nil {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: lvl.story,
		}), r.Context())
		return
	}

	err = u.SolveLevel(r.Context(), id, answer)

	if err == user.ErrInvalidLevelPassword {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage:    id,
			Story:    lvl.story,
			Feedback: fmt.Sprintf("That's not the right answer. If you're stuck, %s", lvl.hint),
		}), r.Context())
		return
	}

	if err != nil {
		slog.Error("user::SolveLevel failed", "err", err, "user", u)
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Stage: id,
			Story: lvl.story,
			Error: "Something broke on our end. Please try again later.",
		}), r.Context())
		return
	}

	view.Render(w, level_templ.Level(level_templ.LevelProps{
		Stage:    id,
		Story:    lvl.story,
		Feedback: "That’s the right answer! You’ve peeled back another layer of the attackers’ defenses. [Continue to Layer Two](/level/2)",
	}), r.Context())
}
