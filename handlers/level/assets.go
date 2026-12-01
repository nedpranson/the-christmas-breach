package level

import (
	_ "embed"
	"net/http"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/user"
	"github.com/nedpranson/the-christmas-breach/core/util/view"
	base_templ "github.com/nedpranson/the-christmas-breach/templates/base"
)

//go:embed assets/workshop_remodel.jpg
var workshopRemodel []byte

//go:embed assets/packet_snowstorm.pcapng
var packetSnowstorm []byte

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

	w.Header().Set("Content-Type", lvl.asset.contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(lvl.asset.data)))
	w.Write(lvl.asset.data[:lvl.asset.offset])
	w.Write([]byte(pass))
	w.Write(lvl.asset.data[lvl.asset.offset+64:])
}
