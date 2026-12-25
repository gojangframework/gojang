package middleware

import (
	"github.com/gojangframework/gojang/app/gojang/http/htmxresponse"
	"github.com/justinas/nosurf"
	"net/http"
	"strings"
)

// CSRF retains nosurf protection and provides an actionable HTML rejection.
func CSRF(next http.Handler) http.Handler {
	handler := nosurf.New(next)
	handler.SetFailureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		htmxresponse.Error(w, r, http.StatusForbidden, "Your session token is invalid. Refresh the page and try again.")
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Limit native multipart uploads before nosurf parses their form token.
		if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/admin/t/") && strings.HasSuffix(r.URL.Path, "/import/preview") {
			r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		}
		handler.ServeHTTP(w, r)
	})
}
