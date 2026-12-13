package settings

import (
	"os"
	"strconv"

	"github.com/nedpranson/the-christmas-breach/core/assert"
)

var (
	HTTPAddr         = ":8080"
	CookieSecure     = true
	TrustForwardedIP = false
)

func init() {
	if value := os.Getenv("HTTP_ADDR"); value != "" {
		HTTPAddr = value
	}

	if value := os.Getenv("COOKIE_SECURE"); value != "" {
		parsed, err := strconv.ParseBool(value)
		assert.NoError(err, "invalid COOKIE_SECURE")
		CookieSecure = parsed
	}

	if value := os.Getenv("TRUST_FORWARDED_IP"); value != "" {
		parsed, err := strconv.ParseBool(value)
		assert.NoError(err, "invalid TRUST_FORWARDED_IP")
		TrustForwardedIP = parsed
	}
}
