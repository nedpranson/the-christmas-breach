package challenge

import (
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/ctf"
)

func Serve04(w http.ResponseWriter, r *http.Request, pass string) {
	blob := ctf.WorkshopRemodel
	indx := ctf.WorkshopRemodelOffset

	blob_len := len(blob)

	assert.Equal(user.LevelPasswordLen, len(pass), "level password length changed; asset offsets assume a fixed width")
	assert.InBounds(indx, user.LevelPasswordLen, blob_len, "asset offset %d out of range", indx)

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(blob_len))

	w.Write(blob[:indx])
	w.Write([]byte(pass))
	w.Write(blob[indx+user.LevelPasswordLen:])
}
