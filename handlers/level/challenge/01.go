package challenge

import "net/http"

func Prep01(w http.ResponseWriter, pass string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "santas_secret_cookie",
		Value:    pass,
		HttpOnly: true,
		Secure:   false, // todo: enable later
		SameSite: http.SameSiteLaxMode,
	})
}
