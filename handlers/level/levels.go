package level

import (
	"net/http"

	levelhandlers "github.com/nedpranson/the-christmas-breach/handlers/level/levels"
)

type level struct {
	story string
	hint  string
	prep  func(w http.ResponseWriter, pass string)
	asset *Asset
}

// Asset is an optional custom endpoint exposed at /level/{id}/{name}.
// method is the HTTP method it handles, or empty to accept any method.
type Asset struct {
	method  string
	name    string
	handler http.HandlerFunc
}

var levels = map[int]level{
	1: {
		story: story1,
		hint:  hint1,
		prep: func(w http.ResponseWriter, pass string) {
			http.SetCookie(w, &http.Cookie{
				Name:     "santas_secret_cookie",
				Value:    pass,
				HttpOnly: true,
				Secure:   false, // todo: enable later
				SameSite: http.SameSiteLaxMode,
			})
		},
	},
	2: {
		story: story2,
		hint:  hint2,
		asset: &Asset{
			method:  http.MethodGet,
			name:    "portal",
			handler: levelhandlers.ReindeerGate,
		},
	},
	3: {
		story: story3,
		hint:  hint3,
		asset: &Asset{
			name:    "telemetry",
			handler: levelhandlers.Telemetry,
		},
	},
	4: {
		story: story4,
		hint:  hint4,
		asset: &Asset{
			method:  http.MethodGet,
			name:    "elf_poetry.txt",
			handler: levelhandlers.Whitespace,
		},
	},
	5: {
		story: story5,
		hint:  hint5,
		asset: &Asset{
			method:  http.MethodGet,
			name:    "workshop_remodel.jpg",
			handler: levelhandlers.WorkshopRemodel,
		},
	},
	6: {
		story: story6,
		hint:  hint6,
		asset: &Asset{
			method:  http.MethodGet,
			name:    "packet_snowstorm.pcapng",
			handler: levelhandlers.PacketSnowstorm,
		},
	},
	7: {
		story: story7,
		hint:  hint7,
	},
	8: {
		story: story8,
		hint:  hint8,
	},
	9: {
		story: story9,
		hint:  hint9,
	},
	10: {
		story: story10,
		hint:  hint10,
	},
}
