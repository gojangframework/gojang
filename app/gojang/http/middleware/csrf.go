package middleware

import (
	"github.com/gojangframework/gojang/app/gojang/http/htmxresponse"
	"github.com/justinas/nosurf"
	"net/http"
)

// CSRF retains nosurf protection and provides an actionable HTML rejection.
func CSRF(next http.Handler) http.Handler {
	handler := nosurf.New(next)
	handler.SetFailureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		htmxresponse.Error(w, r, http.StatusForbidden, "Your session token is invalid. Refresh the page and try again.")
	}))
	return handler
}
