package util

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/url"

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

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func SameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = r.Header.Get("Referer")
	}

	if origin == "" {
		return true
	}

	u, err := url.Parse(origin)
	if err != nil {
		return false
	}

	return u.Host == r.Host
}
