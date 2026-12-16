package level

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/httprate"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	"github.com/nedpranson/the-christmas-breach/handlers/level/challenge"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
)

var downloadRateLimiter = httprate.NewRateLimiter(3, 24*time.Hour)

type Level struct {
	Story string
	Hint  string

	Prep func(w http.ResponseWriter, pass string)

	Method string
	Path   string

	FileBased bool

	Serve func(w http.ResponseWriter, r *http.Request, pass string)
}

var Levels = [user.LevelCount + 1]Level{
	1:  {Prep: challenge.Prep01},
	2:  {Method: "GET", Path: "envelope", Serve: challenge.Serve02},
	3:  {Method: "GET", Path: "elf_poetry.txt", FileBased: true, Serve: challenge.Serve03},
	4:  {Method: "GET", Path: "workshop_remodel.jpg", FileBased: true, Serve: challenge.Serve04},
	5:  {Path: "telemetry", Serve: challenge.Serve05},
	6:  {Method: "GET", Path: "intercepted_signal.txt", FileBased: true, Serve: challenge.Serve06},
	7:  {Method: "GET", Path: "packet_snowstorm.pcapng", FileBased: true, Serve: challenge.Serve07},
	8:  {Method: "GET", Path: "elf_radio_log.txt", FileBased: true, Serve: challenge.Serve08},
	9:  {Method: "GET", Path: "optimize_toys.exe", FileBased: true, Serve: challenge.Serve09},
	10: {Method: "GET", Path: "sleighjacker.exe", FileBased: true, Serve: challenge.Serve10},
}

func init() {
	for id := 1; id <= user.LevelCount; id++ {
		Levels[id].Story, Levels[id].Hint = story(id), hint(id)
	}
}

func RegisterChallenges(mux *http.ServeMux) {
	for id, lvl := range Levels {
		if lvl.Serve == nil {
			continue
		}

		if lvl.Path == "" {
			continue
		}

		pattern := fmt.Sprintf("/level/%d/%s", id, lvl.Path)
		if lvl.Method != "" {
			pattern = lvl.Method + " " + pattern
		}

		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			u := user.FromContext(r.Context())
			if u == nil {
				view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
				return
			}
			if lvl.FileBased && downloadRateLimiter.OnLimit(w, r, fmt.Sprintf("download:%d:%s", u.ID, r.URL.Path)) {
				view.Error(w, base_templ.Error(base_templ.ErrorProps{
					Message: "Download limit reached for this challenge. Please try again tomorrow.",
					Status:  http.StatusTooManyRequests,
				}), r.Context(), http.StatusTooManyRequests)
				return
			}

			lvl.Serve(w, r, u.GenerateLevelPassword(id))
		})
	}
}
