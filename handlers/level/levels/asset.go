package levels

import (
	_ "embed"
	"fmt"
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
)

//go:embed assets/workshop_remodel.jpg
var workshopRemodel []byte

//go:embed assets/packet_snowstorm.pcapng
var packetSnowstorm []byte

const levelPasswordLen = 64

func WorkshopRemodel(w http.ResponseWriter, r *http.Request) {
	serveAsset(w, r, "image/jpeg", workshopRemodel, 0x172)
}

func PacketSnowstorm(w http.ResponseWriter, r *http.Request) {
	serveAsset(w, r, "application/vnd.tcpdump.pcap", packetSnowstorm, 0x2ecf9)
}

func serveAsset(w http.ResponseWriter, r *http.Request, contentType string, data []byte, offset int) {
	u := user.FromContext(r.Context())
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	id := LevelFromContext(r.Context())
	pass := u.GenerateLevelPassword(id)
	assert.True(len(pass) == levelPasswordLen, "level password length changed; asset offsets assume a fixed width")
	assert.True(offset+levelPasswordLen <= len(data),
		fmt.Sprintf("level %d asset offset %d out of range", id, offset))

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Write(data[:offset])
	w.Write([]byte(pass))
	w.Write(data[offset+levelPasswordLen:])
}
