package level

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	"github.com/nedpranson/the-christmas-breach/handlers/level/challenge"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
)

type Level struct {
	Story string
	Hint  string

	Prep func(w http.ResponseWriter, pass string)

	Route string
	Serve func(w http.ResponseWriter, r *http.Request, pass string)
}

var Levels = [user.LevelCount + 1]Level{
	1:  {Prep: challenge.Prep01},
	2:  {Route: "GET /portal", Serve: challenge.Serve02},
	3:  {Route: "/telemetry", Serve: challenge.Serve03},
	4:  {Route: "GET /elf_poetry.txt", Serve: challenge.Serve04},
	5:  {Route: "GET /workshop_remodel.jpg", Serve: challenge.Serve05},
	6:  {Route: "GET /packet_snowstorm.pcapng", Serve: challenge.Serve06},
	9:  {Route: "GET /optimize_toys.exe", Serve: challenge.Serve09},
	10: {Route: "GET /sleighjacker.exe", Serve: challenge.Serve10},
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

		pattern := strings.Replace(lvl.Route, "/", fmt.Sprintf("/level/%d/", id), 1)
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			u := user.FromContext(r.Context())
			if u == nil {
				view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
				return
			}

			lvl.Serve(w, r, u.GenerateLevelPassword(id))
		})
	}
}
