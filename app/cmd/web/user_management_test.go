package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/gojangframework/gojang/app/gojang/models/role"
	"github.com/gojangframework/gojang/app/gojang/models/user"
	"github.com/google/uuid"
)

func TestUserManagementAuthorization(t *testing.T) {
	for _, editor := range []struct {
		name, path, email, password, active, staff, superuser string
	}{
		{"users", "/users", "email", "password", "is_active", "is_staff", "is_superuser"},
		{"admin drawer", "/admin/t/user/records", "Email", "Password", "IsActive", "IsStaff", "IsSuperuser"},
	} {
		t.Run(editor.name, func(t *testing.T) {
			ctx := t.Context()
			client := newAuthorizationClient(t)
			router, sessions := newAuthorizationRouter(t, client)
			staff := addManagedUser(t, client, "staff@example.com", true, false)
			root := addManagedUser(t, client, "root@example.com", true, true)
			addManagedUser(t, client, "inactive@example.com", false, true)
			staffURL := editor.path + "/" + staff.ID.String()
			rootURL := editor.path + "/" + root.ID.String()

			form := func(email, password string, active, superuser bool) url.Values {
				values := url.Values{editor.email: {email}, editor.staff: {"true"}}
				if password != "" {
					values.Set(editor.password, password)
					values.Set("PasswordConfirmation", password)
				}
				if active {
					values.Set(editor.active, "true")
				}
				if superuser {
					values.Set(editor.superuser, "true")
				}
				if editor.name == "admin drawer" {
					values.Set("IsEmailVerified", "true")
				}
				return values
			}
			send := func(actor *models.User, method, path string, values url.Values, status int) {
				t.Helper()
				request := userManagementRequest(t, router, sessions, actor, method, path, values)
				response := httptest.NewRecorder()
				router.ServeHTTP(response, request)
				assertUserManagementStatus(t, request, response, status)
			}

			const password = "Fixture-Password1"
			const newEmail = "new@example.com"
			send(staff, http.MethodPost, editor.path, form(newEmail, password, true, true), http.StatusForbidden)
			send(staff, http.MethodPut, staffURL, form(staff.Email, "", true, true), http.StatusForbidden)
			send(staff, http.MethodPut, rootURL, form("changed@example.com", password, true, true), http.StatusForbidden)
			send(staff, http.MethodPut, rootURL, form(root.Email, "", true, false), http.StatusForbidden)
			send(staff, http.MethodDelete, rootURL, nil, http.StatusForbidden)
			send(root, http.MethodPut, rootURL, form(root.Email, "", true, false), http.StatusConflict)
			send(root, http.MethodPut, rootURL, form(root.Email, "", false, true), http.StatusConflict)
			send(root, http.MethodDelete, rootURL, nil, http.StatusConflict)
			assertManagedUserUnchanged(t, client, staff)
			assertManagedUserUnchanged(t, client, root)

			// Reusing this email also verifies that the denied creation wrote no record.
			send(staff, http.MethodPost, editor.path, form(newEmail, password, true, false), http.StatusOK)
			created := client.User.Query().Where(user.EmailEQ(newEmail)).OnlyX(ctx)
			if created.IsSuperuser {
				t.Fatal("staff created a superuser")
			}
			createdURL := editor.path + "/" + created.ID.String()
			send(staff, http.MethodPut, createdURL, form("edited@example.com", "", true, true), http.StatusForbidden)
			send(staff, http.MethodPut, createdURL, form("edited@example.com", "", true, false), http.StatusOK)
			if saved := client.User.GetX(ctx, created.ID); saved.Email != "edited@example.com" || saved.IsSuperuser {
				t.Fatal("staff edit did not preserve the ordinary user's role")
			}
			send(staff, http.MethodDelete, createdURL, nil, http.StatusOK)

			const backupEmail = "backup@example.com"
			send(root, http.MethodPost, editor.path, form(backupEmail, password, true, true), http.StatusOK)
			backup := client.User.Query().Where(user.EmailEQ(backupEmail)).OnlyX(ctx)
			if !backup.IsSuperuser || !backup.IsActive {
				t.Fatal("superuser could not create another active superuser")
			}
			send(root, http.MethodPut, rootURL, form("updated@example.com", password, true, true), http.StatusOK)
			if saved := client.User.GetX(ctx, root.ID); saved.Email != "updated@example.com" || saved.PasswordHash == root.PasswordHash {
				t.Fatal("authorized credential change was not saved")
			}
			send(root, http.MethodPut, editor.path+"/"+backup.ID.String(), form(backup.Email, "", true, false), http.StatusOK)
			if saved := client.User.GetX(ctx, backup.ID); saved.IsSuperuser {
				t.Fatal("authorized demotion was not saved")
			}
			send(root, http.MethodPut, staffURL, form(staff.Email, "", true, true), http.StatusOK)
			if saved := client.User.GetX(ctx, staff.ID); !saved.IsSuperuser {
				t.Fatal("authorized promotion was not saved")
			}
			send(root, http.MethodDelete, staffURL, nil, http.StatusOK)
			if _, err := client.User.Get(ctx, staff.ID); !models.IsNotFound(err) {
				t.Fatalf("authorized deletion did not remove the other superuser: %v", err)
			}
		})
	}
}

func TestAdminInlineUserAuthorization(t *testing.T) {
	client := newAuthorizationClient(t)
	router, sessions := newAuthorizationRouter(t, client)
	staff := addManagedUser(t, client, "staff@example.com", true, false)
	root := addManagedUser(t, client, "root@example.com", true, true)
	patch := func(actor, target *models.User, field, value string, status int) {
		t.Helper()
		path := "/admin/t/user/records/" + target.ID.String() + "/fields/" + field
		request := userManagementRequest(t, router, sessions, actor, http.MethodPatch, path, url.Values{"value": {value}})
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		assertUserManagementStatus(t, request, response, status)
	}

	patch(staff, staff, "IsSuperuser", "true", http.StatusForbidden)
	patch(staff, root, "IsSuperuser", "false", http.StatusForbidden)
	patch(staff, root, "Email", "changed@example.com", http.StatusForbidden)
	patch(staff, root, "IsActive", "false", http.StatusForbidden)
	patch(root, root, "IsSuperuser", "false", http.StatusConflict)
	patch(root, root, "IsActive", "false", http.StatusConflict)
	assertManagedUserUnchanged(t, client, staff)
	assertManagedUserUnchanged(t, client, root)

	patch(staff, staff, "Email", "staff-edited@example.com", http.StatusOK)
	patch(root, staff, "IsSuperuser", "true", http.StatusOK)
	patch(root, staff, "IsActive", "false", http.StatusOK)
	if saved := client.User.GetX(t.Context(), staff.ID); saved.Email != "staff-edited@example.com" || !saved.IsSuperuser || saved.IsActive {
		t.Fatal("authorized inline edits were not saved")
	}
}

func TestConcurrentSuperuserDeletions(t *testing.T) {
	testConcurrentSuperuserDeletions(t, newAuthorizationClient(t))
}

func TestPostgresConcurrentSuperuserDeletions(t *testing.T) {
	testConcurrentSuperuserDeletions(t, postgresAuthorizationClient(t))
}

func postgresAuthorizationClient(t *testing.T) *models.Client {
	databaseURL := os.Getenv("GOJANG_TEST_POSTGRES_URL")
	if databaseURL == "" {
		t.Skip("set GOJANG_TEST_POSTGRES_URL to test PostgreSQL user mutations")
	}
	pool, _, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	schema := "gojang_users_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := pool.ExecContext(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	address, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := address.Query()
	query.Set("search_path", schema)
	address.RawQuery = query.Encode()
	return openAuthorizationClient(t, address.String())
}

func testConcurrentSuperuserDeletions(t *testing.T, client *models.Client) {
	t.Helper()
	router, sessions := newAuthorizationRouter(t, client)
	first := addManagedUser(t, client, "first@example.com", true, true)
	second := addManagedUser(t, client, "second@example.com", true, true)
	publicDelete := userManagementRequest(t, router, sessions, first, http.MethodDelete, "/users/"+first.ID.String(), nil)
	adminDelete := userManagementRequest(t, router, sessions, second, http.MethodDelete, "/admin/t/user/records/"+second.ID.String(), nil)
	start := make(chan struct{})
	results := make(chan int, 2)
	for _, request := range []*http.Request{publicDelete, adminDelete} {
		go func() {
			<-start
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			results <- response.Code
		}()
	}
	close(start)
	firstStatus, secondStatus := <-results, <-results
	if firstStatus != http.StatusOK && secondStatus != http.StatusOK {
		t.Fatalf("neither concurrent deletion succeeded (HTTP %d, %d)", firstStatus, secondStatus)
	}
	if count := client.User.Query().Where(user.IsActiveEQ(true), user.IsSuperuserEQ(true)).CountX(t.Context()); count != 1 {
		t.Fatalf("%d active superusers remain after concurrent deletions (HTTP %d, %d)", count, firstStatus, secondStatus)
	}
}

func addManagedUser(t *testing.T, client *models.Client, email string, active, superuser bool) *models.User {
	t.Helper()
	u := client.User.Create().SetEmail(email).SetPasswordHash("fixture").SetIsStaff(true).
		SetIsActive(active).SetIsSuperuser(superuser).SetIsEmailVerified(true).SaveX(t.Context())
	if !superuser {
		r := client.Role.Query().Where(role.Slug(authz.Legacy)).OnlyX(t.Context())
		client.UserRole.Create().SetRoleID(r.ID).SetUserID(u.ID).SaveX(t.Context())
	}
	return u
}

func assertManagedUserUnchanged(t *testing.T, client *models.Client, original *models.User) {
	t.Helper()
	saved := client.User.GetX(t.Context(), original.ID)
	if saved.IsSuperuser != original.IsSuperuser || saved.IsActive != original.IsActive ||
		saved.Email != original.Email || saved.PasswordHash != original.PasswordHash {
		t.Fatal("denied request changed the user")
	}
}

func userManagementRequest(t *testing.T, router http.Handler, sessions *scs.SessionManager, actor *models.User, method, path string, values url.Values) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.AddCookie(authorizationCookie(t, sessions, actor))
	addAuthorizationCSRF(t, router, request)
	return request
}

func assertUserManagementStatus(t *testing.T, request *http.Request, response *httptest.ResponseRecorder, status int) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("%s %s returned HTTP %d, want %d\n%s", request.Method, request.URL.Path, response.Code, status, response.Body.String())
	}
	if status == http.StatusForbidden && !strings.Contains(response.Body.String(), "only superusers") {
		t.Fatalf("%s %s was denied outside the user policy", request.Method, request.URL.Path)
	}
}
