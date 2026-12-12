package challenge

import (
	"encoding/hex"
	"math/bits"
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/ctf"
)

func Serve10(w http.ResponseWriter, r *http.Request, pass string) {
	blob := ctf.SleighJacker
	indx := ctf.SleighJackerOffset
	blobLen := len(blob)

	assert.True(len(pass) == user.LevelPasswordLen, "level password length changed; asset offsets assume a fixed width")
	assert.True(indx >= 0 && indx+hex.DecodedLen(len(pass)) <= blobLen, "asset offset %d out of range", indx)

	raw, err := hex.DecodeString(pass)
	assert.NoError(err, "level password must be hex")
	encoded := make([]byte, len(raw))
	previous := byte(0xC3)
	for i, current := range raw {
		rotation := (i % 7) + 1
		mask := byte(0xA7 + 0x3D*i)
		encoded[i] = current ^ bits.RotateLeft8(previous, rotation) ^ mask
		previous = current
	}

	w.Header().Set("Content-Type", "application/vnd.microsoft.portable-executable")
	w.Header().Set("Content-Length", strconv.Itoa(blobLen))

	w.Write(blob[:indx])
	w.Write(encoded)
	w.Write(blob[indx+len(encoded):])
}
