package view

import (
	"context"
	"net/http"

	"github.com/a-h/templ"
)

func Render(w http.ResponseWriter, base templ.Component, ctx context.Context) error {
	h := w.Header()

	h.Set("Content-Type", "text/html; charset=utf-8")
	return base.Render(ctx, w)
}

func Error(w http.ResponseWriter, base templ.Component, ctx context.Context, code int) error {
	h := w.Header()

	// Delete the Content-Length header, which might be for some other content.
	// Assuming the error string fits in the writer's buffer, we'll figure
	// out the correct Content-Length for it later.
	//
	// We don't delete Content-Encoding, because some middleware sets
	// Content-Encoding: gzip and wraps the ResponseWriter to compress on-the-fly.
	// See https://go.dev/issue/66343.
	h.Del("Content-Length")
	h.Set("Content-Type", "text/html; charset=utf-8")

	w.WriteHeader(code)
	return base.Render(ctx, w)
}
