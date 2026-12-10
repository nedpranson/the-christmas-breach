package challange

import (
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/ctf"
)

func Serve09(w http.ResponseWriter, r *http.Request, pass string) {
	blob := ctf.OptimizeToys
	indx := ctf.OptimizeToysOffset

	blob_len := len(blob)

	assert.True(len(pass) == user.LevelPasswordLen, "level password length changed; asset offsets assume a fixed width")
	assert.True(indx >= 0 && indx+user.LevelPasswordLen <= blob_len, "asset offset %d out of range", indx)

	w.Header().Set("Content-Type", "application/vnd.microsoft.portable-executable")
	w.Header().Set("Content-Length", strconv.Itoa(blob_len))

	enc := []byte(pass)
	for i := range enc {
		enc[i] ^= 0x69
	}

	w.Write(blob[:indx])
	w.Write(enc)
	w.Write(blob[indx+user.LevelPasswordLen:])
}
