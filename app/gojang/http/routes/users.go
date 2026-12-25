package routes

import (
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/gojangframework/gojang/app/gojang/http/handlers"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
)

func UserRoutes(handler *handlers.UserHandler, sm *scs.SessionManager, client *models.Client) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequireAuth(sm, client))
	r.Use(middleware.RequireStaffOrAdmin)

	// All user management routes check permissions in handler
	r.Get("/", handler.Index)
	r.With(middleware.RequirePermission("users.create")).Get("/new", handler.New)
	r.With(middleware.RequirePermission("users.create")).Post("/", handler.Create)
	r.With(middleware.RequirePermission("users.update")).Get("/{id}/edit", handler.Edit)
	r.With(middleware.RequirePermission("users.delete")).Get("/{id}/delete", handler.DeleteConfirm)
	r.With(middleware.RequirePermission("users.update")).Put("/{id}", handler.Update)
	r.With(middleware.RequirePermission("users.delete")).Delete("/{id}", handler.Delete)

	return r
}
