package challenge

import (
	"io"
	"net/http"
)

func Serve05(w http.ResponseWriter, r *http.Request, pass string) {
	switch r.Method {
	case http.MethodGet:
		http.Error(w, "Rudolph is busy preparing for Christmas. Come back with a better request.", http.StatusBadRequest)
	case http.MethodOptions:
		io.WriteString(w, "Rudolph's telemetry report: The most popular answer to this level is: "+pass)
	default:
		http.Error(w, "Nice try, Grinch! Rudolph doesn't recognize that request.", http.StatusNotFound)
	}
}
