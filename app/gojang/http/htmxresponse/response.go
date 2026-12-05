// Package htmxresponse provides shared, view-independent HTML response mechanics.
package htmxresponse

import (
	"bytes"
	"fmt"
	"html"
	"net/http"
)

type buffer struct {
	body   bytes.Buffer
	header http.Header
}

func (b *buffer) Header() http.Header         { return b.header }
func (b *buffer) Write(p []byte) (int, error) { return b.body.Write(p) }
func (b *buffer) WriteHeader(int)             {}

// Render prepares the entire response before committing headers or content.
func Render(w http.ResponseWriter, status int, render func(http.ResponseWriter) error) error {
	b := &buffer{header: w.Header().Clone()}
	if err := render(b); err != nil {
		return err
	}
	for key, values := range b.header {
		w.Header()[key] = values
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write(b.body.Bytes())
	return err
}

// Error returns escaped, swappable HTML without destroying the current editor.
func Error(w http.ResponseWriter, r *http.Request, status int, message string) {
	Vary(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Retarget", "#request-errors")
		w.Header().Set("HX-Reswap", "innerHTML")
	}
	w.WriteHeader(status)
	fmt.Fprintf(w, `<div class="alert alert-error" role="alert">%s</div>`, html.EscapeString(message))
}

// Vary preserves other middleware's cache negotiation fields.
func Vary(w http.ResponseWriter) {
	w.Header().Add("Vary", "HX-Request, HX-Request-Type")
}
