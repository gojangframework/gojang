package main

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/role"
)

func TestRoleChangesAcrossAdminAndPublicRoutes(t *testing.T) {
	testRoleChanges(t, newAuthorizationClient(t))
}

func TestPostgresRoleChanges(t *testing.T) { testRoleChanges(t, postgresAuthorizationClient(t)) }

func testRoleChanges(t *testing.T, c *models.Client) {
	ctx := t.Context()
	router, sessions := newAuthorizationRouter(t, c)
	root := addManagedUser(t, c, "root@rbac.test", true, true)
	reader := c.User.Create().SetEmail("reader@rbac.test").SetPasswordHash("fixture").SetIsEmailVerified(true).SaveX(ctx)
	post := c.Post.Create().SetSubject("Test").SetBody("Example").SetAuthor(root).SaveX(ctx)
	send := func(actor *models.User, method, path string, form url.Values, status int) string {
		req := userManagementRequest(t, router, sessions, actor, method, path, form)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: got %d want %d: %.300s", method, path, w.Code, status, w.Body.String())
		}
		return w.Body.String()
	}
	access := "/admin/access"
	send(root, "POST", access, url.Values{"action": {"create"}, "name": {"Reviewer"}, "grant": {"admin.access", "posts.view"}}, 303)
	r := c.Role.Query().Where(role.Name("Reviewer")).OnlyX(ctx)
	form := url.Values{"action": {"assign"}, "user": {reader.ID.String()}, "role": {r.ID.String()}}
	send(root, "POST", access, form, 303)
	unauthorized := userManagementRequest(t, router, sessions, reader, "POST", access, form)
	denied := httptest.NewRecorder()
	router.ServeHTTP(denied, unauthorized)
	if denied.Code != 303 || denied.Header().Get("Location") != "/404" {
		t.Fatal("role delegation was not blocked")
	}
	path := "/admin/t/post/records/" + post.ID.String()
	grid := send(reader, "GET", "/admin/t/post/grid", nil, 200)
	if strings.Contains(grid, "Add record") || strings.Contains(grid, "hx-patch") || strings.Contains(grid, root.Email) {
		t.Fatal("restricted grid leaked actions or related data")
	}
	send(reader, "GET", "/admin/t/user/grid", nil, 404)
	for _, internal := range []string{"role", "permission", "rolepermission", "userrole"} {
		send(root, "GET", "/admin/t/"+internal+"/grid", nil, 404)
	}
	drawer := send(reader, "GET", path, nil, 200)
	if strings.Contains(drawer, "hx-delete") || strings.Contains(drawer, "type=\"submit\"") {
		t.Fatal("read-only drawer exposed actions")
	}
	send(root, "POST", access, url.Values{"action": {"delete"}, "role": {r.ID.String()}}, 400)
	staff := addManagedUser(t, c, "admin@rbac.test", true, false)
	send(staff, "DELETE", "/users/"+reader.ID.String(), nil, 403)
	send(staff, "PATCH", "/admin/t/user/records/"+reader.ID.String()+"/fields/Email", url.Values{"value": {"changed@example.com"}}, 403)
	send(reader, "GET", "/admin/t/post/records/new", nil, 403)
	send(reader, "POST", "/admin/t/post/records", nil, 403)
	send(reader, "PUT", path, nil, 403)
	send(reader, "PATCH", path+"/fields/Subject", url.Values{"value": {"changed"}}, 403)
	send(reader, "DELETE", path, nil, 403)
	send(reader, "DELETE", "/posts/"+post.ID.String(), nil, 403)
	send(reader, "POST", "/posts", nil, 403)
	send(reader, "GET", "/users", nil, 303)
	send(root, "POST", access, url.Values{"action": {"update"}, "role": {r.ID.String()}, "name": {"Reviewer"}, "grant": {"unknown.key"}}, 400)
	send(reader, "GET", "/admin/t/post/grid", nil, 200)
	form.Set("action", "revoke")
	send(root, "POST", access, form, 303)
	send(reader, "GET", "/admin/t/post/grid", nil, 303)
	send(root, "POST", access, url.Values{"action": {"delete"}, "role": {r.ID.String()}}, 303)
	if c.Post.GetX(ctx, post.ID).Subject != "Test" {
		t.Fatal("denied write changed post")
	}
}
