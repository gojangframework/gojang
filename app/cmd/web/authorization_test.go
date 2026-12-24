package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/gojangframework/gojang/app/gojang/admin"
	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/config"
	"github.com/gojangframework/gojang/app/gojang/http/handlers"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/http/routes"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/gojangframework/gojang/app/gojang/views/renderers"
	"github.com/gojangframework/gojang/app/posts"
	"github.com/justinas/nosurf"
)

func TestRouteAuthorization(t *testing.T) {
	ctx := t.Context()
	client := newAuthorizationClient(t)
	createUser := func(email string, staff bool) *models.User {
		t.Helper()
		user, err := client.User.Create().SetEmail(email).SetPasswordHash("fixture").
			SetIsStaff(staff).SetIsEmailVerified(true).Save(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return user
	}
	owner := createUser("owner@example.com", false)
	other := createUser("other@example.com", false)
	staff := createUser("staff@example.com", true)
	post, err := client.Post.Create().SetSubject("Existing post").SetBody("Body").SetAuthor(owner).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	router, sessions := newAuthorizationRouter(t, client)

	adminURL := "/admin/t/post/grid"
	postURL := "/posts/" + post.ID.String()
	for _, tc := range []struct {
		name, method, url string
		user              *models.User
		status            int
		location          string
	}{
		{"anonymous admin grid", http.MethodGet, adminURL, nil, http.StatusSeeOther, "/login?next=" + adminURL},
		{"non-staff admin grid", http.MethodGet, adminURL, owner, http.StatusSeeOther, "/404"},
		{"non-staff admin delete", http.MethodDelete, "/admin/t/post/records/" + post.ID.String(), owner, http.StatusSeeOther, "/404"},
		{"staff admin grid", http.MethodGet, adminURL, staff, http.StatusOK, ""},
		{"owner post edit", http.MethodGet, postURL + "/edit", owner, http.StatusOK, ""},
		{"other user's post edit", http.MethodGet, postURL + "/edit", other, http.StatusForbidden, ""},
		{"other user's post update", http.MethodPut, postURL, other, http.StatusForbidden, ""},
		{"other user's post delete", http.MethodDelete, postURL, other, http.StatusForbidden, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.url, nil)
			if tc.method == http.MethodPut {
				request = httptest.NewRequest(tc.method, tc.url, strings.NewReader("subject=Changed&body=Changed"))
				request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			if tc.user != nil {
				request.AddCookie(authorizationCookie(t, sessions, tc.user))
			}
			if tc.method != http.MethodGet {
				addAuthorizationCSRF(t, router, request)
			}
			if tc.url == postURL+"/edit" {
				request.Header.Set("HX-Request", "true")
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status || response.Header().Get("Location") != tc.location {
				t.Fatalf("got HTTP %d Location %q, want HTTP %d Location %q", response.Code, response.Header().Get("Location"), tc.status, tc.location)
			}
			if tc.status == http.StatusForbidden && strings.Contains(response.Body.String(), "Your session token is invalid") {
				t.Fatal("request failed CSRF before reaching the ownership check")
			}
		})
	}
	saved, err := client.Post.Get(ctx, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Subject != post.Subject || saved.Body != post.Body {
		t.Fatal("an unauthorized request changed the post")
	}
}

func newAuthorizationClient(t *testing.T) *models.Client {
	t.Helper()
	return openAuthorizationClient(t, "sqlite://"+filepath.ToSlash(filepath.Join(t.TempDir(), "auth.db")))
}

func openAuthorizationClient(t *testing.T, databaseURL string) *models.Client {
	t.Helper()
	client, err := db.NewClient(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	if err := db.AutoMigrate(t.Context(), client); err != nil {
		t.Fatal(err)
	}
	return client
}

func newAuthorizationRouter(t *testing.T, client *models.Client) (http.Handler, *scs.SessionManager) {
	t.Helper()
	if _, err := authz.Sync(t.Context(), client, false); err != nil {
		t.Fatal(err)
	}
	sessions := middleware.NewSessionManager(&config.Config{Debug: true, SessionLifetime: time.Hour})
	publicRenderer, err := renderers.NewRenderer(true, renderers.WithSessionManager(sessions))
	if err != nil {
		t.Fatal(err)
	}
	adminRenderer, err := admin.NewAdminRenderer(true)
	if err != nil {
		t.Fatal(err)
	}
	registry := admin.NewRegistry(client)
	admin.RegisterModels(registry)
	router := chi.NewRouter()
	router.Use(sessions.LoadAndSave)
	router.Use(middleware.LoadUser(sessions, client))
	router.Use(middleware.CSRF)
	router.Get("/csrf-token", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(nosurf.Token(r)))
	})
	router.Mount("/posts", posts.PostRoutes(posts.NewPostHandler(client, publicRenderer), sessions, client))
	router.Mount("/users", routes.UserRoutes(handlers.NewUserHandler(client, publicRenderer), sessions, client))
	router.Mount("/admin", admin.AdminRoutes(admin.NewHandler(registry, adminRenderer, client), sessions, client))
	return router, sessions
}

func authorizationCookie(t *testing.T, sessions *scs.SessionManager, actor *models.User) *http.Cookie {
	t.Helper()
	ctx, err := sessions.Load(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	sessions.Put(ctx, "user_id", actor.ID.String())
	token, _, err := sessions.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: sessions.Cookie.Name, Value: token}
}

func addAuthorizationCSRF(t *testing.T, router http.Handler, request *http.Request) {
	t.Helper()
	csrf := httptest.NewRecorder()
	router.ServeHTTP(csrf, httptest.NewRequest(http.MethodGet, "/csrf-token", nil))
	if csrf.Code != http.StatusOK || csrf.Body.Len() < 32 || len(csrf.Result().Cookies()) == 0 {
		t.Fatalf("CSRF setup returned HTTP %d, token length %d and %d cookies", csrf.Code, csrf.Body.Len(), len(csrf.Result().Cookies()))
	}
	request.Header.Set("X-CSRF-Token", csrf.Body.String())
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, cookie := range csrf.Result().Cookies() {
		request.AddCookie(cookie)
	}
}
