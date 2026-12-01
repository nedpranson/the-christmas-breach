package level

import "net/http"

type level struct {
	story string
	hint  string
	prep  func(w http.ResponseWriter, r *http.Request, pass string)
	asset *levelAsset
}

var levels = map[int]level{
	1: {
		story: story1,
		hint:  hint1,
		prep: func(w http.ResponseWriter, r *http.Request, pass string) {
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
	},
	3: {
		story: story3,
		hint:  hint3,
	},
	4: {
		story: story4,
		hint:  hint4,
	},
	5: {
		story: story5,
		hint:  hint5,
		asset: &levelAsset{name: "workshop_remodel.jpg", contentType: "image/jpeg", data: workshopRemodel, offset: 0x172},
	},
	6: {
		story: story6,
		hint:  hint6,
		asset: &levelAsset{name: "packet_snowstorm.pcapng", contentType: "application/vnd.tcpdump.pcap", data: packetSnowstorm, offset: 0x2ecf9},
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
