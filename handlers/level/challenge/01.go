package challenge

import (
	"net/http"

	"github.com/nedpranson/the-christmas-breach/core/settings"
)

func Prep01(w http.ResponseWriter, pass string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "santas_secret_cookie",
		Value:    pass,
		HttpOnly: true,
		Secure:   settings.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
