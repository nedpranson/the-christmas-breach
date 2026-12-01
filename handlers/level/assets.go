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

var assets = map[int]levelAsset{
	5: {name: "workshop_remodel.jpg", contentType: "image/jpeg", data: workshopRemodel, offset: 0x172},
	6: {name: "packet_snowstorm.pcapng", contentType: "application/vnd.tcpdump.pcap", data: packetSnowstorm, offset: 0x2ECF9},
}

func Asset(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	asset, ok := assets[id]
	if !ok || r.PathValue("file") != asset.name {
		view.Error(w, base_templ.ErrorNotFound(), r.Context(), http.StatusNotFound)
		return
	}

	u := user.FromContext(r.Context())
	if u == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	pass := u.GenerateLevelPassword(id)

	w.Header().Set("Content-Type", asset.contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(asset.data)))
	w.Write(asset.data[:asset.offset])
	w.Write([]byte(pass))
	w.Write(asset.data[asset.offset+64:])
}
