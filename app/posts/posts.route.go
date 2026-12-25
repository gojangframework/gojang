package posts

import (
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
)

func PostRoutes(handler *PostHandler, sm *scs.SessionManager, client *models.Client) chi.Router {
	r := chi.NewRouter()

	// Public routes
	r.Get("/", handler.Index) // Lists all posts (public)

	// Protected routes - auth required
	r.Group(func(auth chi.Router) {
		auth.Use(middleware.RequireAuth(sm, client))

		auth.With(middleware.RequirePermission("posts.create")).Get("/new", handler.New)
		auth.With(middleware.RequirePermission("posts.create")).Post("/", handler.Create)
		auth.Get("/{id}/edit", handler.Edit)            // Handler checks ownership
		auth.Get("/{id}/delete", handler.DeleteConfirm) // Handler checks ownership
		auth.Put("/{id}", handler.Update)               // Handler checks ownership
		auth.Delete("/{id}", handler.Delete)            // Handler checks ownership
	})

	return r
}
