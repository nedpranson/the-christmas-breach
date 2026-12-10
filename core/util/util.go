package util

import (
	"crypto/rand"
	"net"
	"net/http"

	twmerge "github.com/Oudwins/tailwind-merge-go"
	"github.com/go-chi/httprate"

	"github.com/nedpranson/the-christmas-breach/core/assert"
)

func CryptoRandomBytes(n int) []byte {
	buf := make([]byte, n)
	_, err := rand.Read(buf)
	assert.NoError(err, "crypto/rand.Read")
	return buf
}

func TwMerge(classes ...string) string {
	return twmerge.Merge(classes...)
}

func KeyByIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return httprate.CanonicalizeIP(ip)
}
