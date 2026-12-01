package level

import "net/http"

func prepLevel1(w http.ResponseWriter, r *http.Request, pass string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "santas_secret_cookie",
		Value:    pass,
		HttpOnly: true,
		Secure:   false, // todo: enable later
		SameSite: http.SameSiteLaxMode,
	})
}
