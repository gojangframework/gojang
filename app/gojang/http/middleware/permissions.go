package middleware

import (
	"net/http"

	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/google/uuid"
)

const (
	PermissionViewAnyPost   = "posts.view"
	PermissionEditAnyPost   = "posts.update"
	PermissionDeleteAnyPost = "posts.delete"
	PermissionManageUsers   = "users.update"
)

func RequirePermission(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !authz.Can(r.Context(), key) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func CanUser(r *http.Request, key string) bool { return authz.Can(r.Context(), key) }

func OwnsResource(r *http.Request, owner uuid.UUID) bool { return authz.From(r.Context()).Owns(owner) }

func GetUserFromRequest(r *http.Request) *models.User { return GetUser(r.Context()) }
