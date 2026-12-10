package level

import (
	_ "embed"
	"fmt"
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
)

//go:embed assets/workshop_remodel.jpg
var workshopRemodel []byte

//go:embed assets/packet_snowstorm.pcapng
var packetSnowstorm []byte

// levelPasswordLen is the number of bytes GenerateLevelPassword replaces
// at each asset's offset. The offsets in levels are only valid for this length.
const levelPasswordLen = 64

type levelAsset struct {
	name        string
	contentType string
	data        []byte
	offset      int
}

func Asset(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	lvl, ok := levels[id]
	if !ok {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	if lvl.asset == nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	if r.PathValue("file") != lvl.asset.name {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	u := user.FromContext(r.Context())
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	pass := u.GenerateLevelPassword(id)
	assert.True(len(pass) == levelPasswordLen, "level password length changed; asset offsets assume a fixed width")
	assert.True(lvl.asset.offset >= 0 && lvl.asset.offset+levelPasswordLen <= len(lvl.asset.data),
		fmt.Sprintf("level %d asset offset %d out of range for %s", id, lvl.asset.offset, lvl.asset.name))

	w.Header().Set("Content-Type", lvl.asset.contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(lvl.asset.data)))
	w.Write(lvl.asset.data[:lvl.asset.offset])
	w.Write([]byte(pass))
	w.Write(lvl.asset.data[lvl.asset.offset+levelPasswordLen:])
}
