package middleware

import (
	"net"
	"net/http"
	"strings"
)

// TrustForwardedIP uses the first valid X-Forwarded-For address as the
// request's remote address. Enable it only when the app is reachable solely
// through a trusted reverse proxy.
func TrustForwardedIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forwarded := r.Header.Get("X-Forwarded-For")
		if forwarded != "" {
			for _, candidate := range strings.Split(forwarded, ",") {
				ip := net.ParseIP(strings.TrimSpace(candidate))
				if ip != nil {
					r.RemoteAddr = ip.String()
					break
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}
