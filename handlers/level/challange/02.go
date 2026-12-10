package challange

import "net/http"

func Serve02(w http.ResponseWriter, r *http.Request, pass string) {
	w.Header().Set("X-Reindeer-Password", pass)
	http.Error(w, "Forbidden", http.StatusForbidden)
}
