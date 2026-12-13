package challenge

import (
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strconv"
)

const hexAlpha = "0123456789abcdef"

func Serve05(w http.ResponseWriter, r *http.Request, pass string) {
	layer1 := caesarHex(pass, 5)
	layer2 := base64.StdEncoding.EncodeToString([]byte(layer1))
	layer3 := hex.EncodeToString([]byte(layer2))

	body := "NORTH POLE RADIO INTERCEPT // CHANNEL: SLEIGH-NET-7\n" +
		"STATUS: ENCRYPTED (the Grinch said \"unbreakable\" lol)\n" +
		"--- BEGIN SIGNAL ---\n" +
		layer3 + "\n" +
		"--- END SIGNAL ---\n"

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="intercepted_signal.txt"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))

	w.Write([]byte(body))
}

func caesarHex(s string, shift int) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		idx := -1
		for j := 0; j < len(hexAlpha); j++ {
			if s[i] == hexAlpha[j] {
				idx = j
				break
			}
		}
		if idx == -1 {
			out[i] = s[i]
			continue
		}
		out[i] = hexAlpha[(idx+shift)%len(hexAlpha)]
	}
	return string(out)
}
