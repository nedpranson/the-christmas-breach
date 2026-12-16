package challenge

import (
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/ctf"
)

func Serve07(w http.ResponseWriter, r *http.Request, pass string) {
	blob := ctf.PacketSnowstorm
	indx := ctf.PacketSnowstormOffset

	blob_len := len(blob)

	assert.Equal(user.LevelPasswordLen, len(pass), "level password length changed; asset offsets assume a fixed width")
	assert.InBounds(indx, user.LevelPasswordLen, blob_len, "asset offset %d out of range", indx)

	w.Header().Set("Content-Type", "application/vnd.tcpdump.pcap")
	w.Header().Set("Content-Length", strconv.Itoa(blob_len))

	w.Write(blob[:indx])
	w.Write([]byte(pass))
	w.Write(blob[indx+user.LevelPasswordLen:])
}
