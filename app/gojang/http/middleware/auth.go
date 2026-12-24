package middleware

import (
	"context"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/google/uuid"
)

type contextKey string

const userContextKey contextKey = "user"

// RequireAuth middleware ensures user is authenticated
func RequireAuth(sm *scs.SessionManager, client *models.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userIDStr := sm.GetString(r.Context(), "user_id")
			if userIDStr == "" {
				// Check if htmx request
				if r.Header.Get("HX-Request") == "true" {
					w.Header().Set("HX-Redirect", "/login")
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				http.Redirect(w, r, "/login?next="+r.URL.Path, http.StatusSeeOther)
				return
			}

			// Parse UUID
			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				sm.Destroy(r.Context())
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			// Load user and add to context
			user := GetUser(r.Context())
			if user == nil || user.ID != userID {
				user, err = client.User.Get(r.Context(), userID)
			}
			if err != nil || !user.IsActive {
				sm.Destroy(r.Context())
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			if !user.IsEmailVerified && !isEmailVerificationPath(r.URL.Path) {
				if r.Header.Get("HX-Request") == "true" {
					w.Header().Set("HX-Redirect", "/register-verify-email")
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				http.Redirect(w, r, "/register-verify-email", http.StatusSeeOther)
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, user)
			if !authz.From(ctx).Owns(user.ID) {
				p, err := authz.Resolve(ctx, client, user)
				if err != nil {
					http.Error(w, "Cannot load permissions", 500)
					return
				}
				ctx = authz.With(ctx, p)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func isEmailVerificationPath(path string) bool {
	switch path {
	case "/register-verify-email", "/register-send-verification-email", "/verify-email", "/logout":
		return true
	default:
		return false
	}
}

// RequireStaff checks workspace access. Use RequirePermission for feature routes.
func RequireStaff(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUser(r.Context())
		if user == nil || !authz.Can(r.Context(), authz.AdminAccess) {
			http.Redirect(w, r, "/404", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAdmin middleware ensures user is superuser
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUser(r.Context())
		if user == nil || !user.IsSuperuser {
			http.Redirect(w, r, "/404", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireStaffOrAdmin is the legacy user directory gate. Prefer RequirePermission.
func RequireStaffOrAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUser(r.Context())
		if user == nil || !authz.Can(r.Context(), "users.view") {
			http.Redirect(w, r, "/404", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LoadUser middleware loads the user from session if available (doesn't require auth)
func LoadUser(sm *scs.SessionManager, client *models.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userIDStr := sm.GetString(r.Context(), "user_id")
			if userIDStr != "" {
				// Parse UUID
				userID, err := uuid.Parse(userIDStr)
				if err == nil {
					// Load user and add to context
					user, err := client.User.Get(r.Context(), userID)
					if err == nil && user.IsActive {
						ctx := context.WithValue(r.Context(), userContextKey, user)
						p, err := authz.Resolve(ctx, client, user)
						if err != nil {
							http.Error(w, "Cannot load permissions", 500)
							return
						}
						r = r.WithContext(authz.With(ctx, p))
					} else {
						// Invalid session, destroy it
						sm.Destroy(r.Context())
					}
				} else {
					// Invalid UUID in session, destroy it
					sm.Destroy(r.Context())
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// GetUser retrieves the authenticated user from context
func GetUser(ctx context.Context) *models.User {
	user, _ := ctx.Value(userContextKey).(*models.User)
	return user
}
