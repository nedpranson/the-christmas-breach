package level

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/httprate"
	core_level "github.com/nedpranson/the-christmas-breach/core/level"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
	level_templ "github.com/nedpranson/the-christmas-breach/templates/level"
)

var answerRateLimiter = httprate.NewRateLimiter(15, 30*time.Minute)

func Level(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	if id < 1 || id > user.LevelCount {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	lvl := core_level.Levels[id]

	u := user.FromContext(r.Context())
	if u == nil {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Level:           id,
			Story:           lvl.Story,
			ShowLoginPrompt: true,
		}), r.Context())
		return
	}

	if lvl.Prep != nil {
		lvl.Prep(w, u.GenerateLevelPassword(id))
	}

	solvedPassword := ""
	downloadURL := ""
	if lvl.FileBased && lvl.Path != "" {
		downloadURL = fmt.Sprintf("/level/%d/%s", id, lvl.Path)
	}

	if u.IsLevelCompleted(id) {
		solvedPassword = u.GenerateLevelPassword(id)
	}

	view.Render(w, level_templ.Level(level_templ.LevelProps{
		Level:          id,
		Story:          lvl.Story,
		DownloadURL:    downloadURL,
		SolvedPassword: solvedPassword,
	}), r.Context())
}

func LevelPost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	if id < 1 || id > user.LevelCount {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	lvl := core_level.Levels[id]

	answer := strings.TrimSpace(r.FormValue("answer"))

	u := user.FromContext(r.Context())
	if u == nil {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Level:           id,
			Story:           lvl.Story,
			ShowLoginPrompt: true,
		}), r.Context())
		return
	}
	if answerRateLimiter.OnLimit(w, r, fmt.Sprintf("answer:%d", u.ID)) {
		view.Error(w, base_templ.Error(base_templ.ErrorProps{
			Message: "Too many answers submitted. Please try again later.",
			Status:  http.StatusTooManyRequests,
		}), r.Context(), http.StatusTooManyRequests)
		return
	}

	if u.IsLevelCompleted(id) {
		view.Error(w, base_templ.Error(base_templ.ErrorProps{
			Message: "There is nothing new to solve here.",
			Status:  http.StatusConflict,
		}), r.Context(), http.StatusConflict)
		return
	}

	downloadURL := ""
	if lvl.FileBased && lvl.Path != "" {
		downloadURL = fmt.Sprintf("/level/%d/%s", id, lvl.Path)
	}

	err = u.SolveLevel(r.Context(), id, answer)
	if err == user.ErrInvalidLevelPassword {
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Level:       id,
			Story:       lvl.Story,
			DownloadURL: downloadURL,
			Feedback:    fmt.Sprintf("That's not the right answer. If you're stuck, %s", lvl.Hint),
		}), r.Context())
		return
	}
	if err != nil {
		slog.Error("user::SolveLevel failed", "err", err, "username", u.Username)
		view.Render(w, level_templ.Level(level_templ.LevelProps{
			Level:       id,
			Story:       lvl.Story,
			DownloadURL: downloadURL,
			Error:       "Something broke on our end. Please try again later.",
		}), r.Context())
		return
	}

	feedback := "That’s the right answer! You’ve peeled back another layer of the attackers’ defenses."
	if id < user.LevelCount {
		feedback += fmt.Sprintf(` <a href="/level/%d" class="text-primary outline-none hover:text-selection-primary focus:text-selection-primary">[ Continue to Level %d ]</a>`, id+1, id+1)
	} else {
		feedback = "That's the right answer! You've saved Christmas! The elves are already taking credit for your work, and thanks to the NDA you signed with Santa, you can't even correct them. But deep down, we'll know. Merry Christmas, hero!"
	}

	view.Render(w, level_templ.Level(level_templ.LevelProps{
		Level:          id,
		Story:          lvl.Story,
		DownloadURL:    downloadURL,
		SolvedPassword: u.GenerateLevelPassword(id),
		Feedback:       feedback,
	}), r.Context())
}
