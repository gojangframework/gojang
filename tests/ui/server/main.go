//go:build uitest

// This isolated fixture never loads .env, opens application databases, or sends email.
package main

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/gojangframework/gojang/app/gojang/admin"
	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/http/handlers"
	"github.com/gojangframework/gojang/app/gojang/http/htmxresponse"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/gojangframework/gojang/app/gojang/utils"
	"github.com/gojangframework/gojang/app/gojang/views"
	"github.com/gojangframework/gojang/app/gojang/views/renderers"
	"github.com/gojangframework/gojang/app/posts"
)

type recaptcha struct{}

func (recaptcha) SiteKey() string { return "test-site-key" }

func (recaptcha) ScriptURL() string {
	return "https://www.google.com/recaptcha/api.js?render=test-site-key"
}

func (recaptcha) Verify(_ context.Context, token, action, ip string) error {
	if token != "test-token" {
		return fmt.Errorf("invalid test token")
	}
	return nil
}

type mailer struct{}

func (mailer) SendHTMLEmail([]string, string, string) error { return nil }

func (mailer) SendPasswordResetEmail(string, string) error { return nil }

func main() {
	ctx := context.Background()
	client, err := db.NewClient("sqlite://file:htmx-ui?mode=memory&cache=shared")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatal(err)
	}
	passwordHash, err := utils.HashPassword("component-review-password")
	if err != nil {
		log.Fatal(err)
	}
	user, err := client.User.Create().SetEmail("ui@example.com").SetPasswordHash(passwordHash).SetIsStaff(true).SetIsSuperuser(true).SetIsActive(true).SetIsEmailVerified(true).Save(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := client.User.Create().SetEmail("viewer@example.com").SetPasswordHash(passwordHash).SetIsActive(true).SetIsEmailVerified(true).Save(ctx); err != nil {
		log.Fatal(err)
	}
	if _, err := authz.Sync(ctx, client, false); err != nil {
		log.Fatal(err)
	}
	sessions := scs.New()
	sessions.Cookie.Secure = false
	sessions.Lifetime = time.Hour
	renderer, err := renderers.NewRenderer(false, renderers.WithSessionManager(sessions))
	if err != nil {
		log.Fatal(err)
	}
	ar, err := admin.NewAdminRenderer(false)
	if err != nil {
		log.Fatal(err)
	}
	registry := admin.NewRegistry(client)
	admin.RegisterModels(registry)
	auth := handlers.NewAuthHandler(client, sessions, renderer, mailer{}, "http://127.0.0.1:18088", true, recaptcha{})
	router := chi.NewRouter()
	router.Use(middleware.SecurityHeadersWithOptions(middleware.SecurityOptions{Debug: true, ScriptSrc: []string{"'self'", "'unsafe-inline'", "https://www.google.com"}}))
	router.Use(sessions.LoadAndSave)
	router.Use(middleware.LoadUser(sessions, client))
	router.Use(middleware.CSRF)
	setupComponentRoutes(router, renderer)
	setupAddedComponentRoutes(router, renderer)
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	// Reset only this fixture's in-memory posts between browser cases.
	router.Post("/test/reset", func(w http.ResponseWriter, r *http.Request) {
		if _, err := client.Post.Delete().Exec(r.Context()); err != nil {
			http.Error(w, "fixture reset failed", 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	router.Post("/test/login", func(w http.ResponseWriter, r *http.Request) {
		sessions.Put(r.Context(), "user_id", user.ID.String())
		w.WriteHeader(204)
	})
	router.Get("/test/error/{status}", func(w http.ResponseWriter, r *http.Request) {
		var code int
		fmt.Sscan(chi.URLParam(r, "status"), &code)
		htmxresponse.Error(w, r, code, "Test error <escaped>")
	})
	router.Get("/", func(w http.ResponseWriter, r *http.Request) { renderer.Render(w, r, "home.html", nil) })
	router.Get("/login", auth.LoginGET)
	router.Post("/login", auth.LoginPOST)
	router.Post("/logout", auth.LogoutPOST)
	router.Get("/register", auth.RegisterGET)
	router.Post("/register", auth.RegisterPOST)
	router.Get("/forgot-password", auth.ForgotPasswordGET)
	router.Post("/forgot-password", auth.ForgotPasswordPOST)
	router.Mount("/posts", posts.PostRoutes(posts.NewPostHandler(client, renderer), sessions, client))
	router.Mount("/admin", admin.AdminRoutes(admin.NewHandler(registry, ar, client), sessions, client))
	static, _ := fs.Sub(views.StaticFiles, "static")
	router.Handle("/static/*", http.StripPrefix("/static", http.FileServer(http.FS(static))))
	componentAssets, err := views.NewComponentAssets()
	if err != nil {
		log.Fatal(err)
	}
	router.Handle("/static/components.css", componentAssets)
	router.Handle("/static/components.js", componentAssets)
	adminStatic, _ := fs.Sub(admin.ViewFiles, "views")
	router.Handle("/admin/static/*", http.StripPrefix("/admin/static", http.FileServer(http.FS(adminStatic))))
	log.Fatal(http.ListenAndServe("127.0.0.1:18088", router))
}
