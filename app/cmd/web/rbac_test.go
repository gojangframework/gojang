package main

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/permission"
	"github.com/gojangframework/gojang/app/gojang/models/role"
	"github.com/gojangframework/gojang/app/gojang/models/user"
	"github.com/google/uuid"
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

func TestAccessWorkspaceQueries(t *testing.T) {
	testAccessWorkspaceQueries(t, newAuthorizationClient(t), 10000)
}
func TestPostgresAccessWorkspaceQueries(t *testing.T) {
	testAccessWorkspaceQueries(t, postgresAuthorizationClient(t), 80)
}

func testAccessWorkspaceQueries(t *testing.T, c *models.Client, size int) {
	ctx := t.Context()
	root := addManagedUser(t, c, "workspace-root@rbac.test", true, true)
	router, sessions := newAuthorizationRouter(t, c)
	// The access page must keep the large account directory out of the role list.
	for i := 0; i < size; i += 100 {
		var batch []*models.UserCreate
		for j := i; j < min(size, i+100); j++ {
			batch = append(batch, c.User.Create().SetEmail(fmt.Sprintf("workspace-%05d@rbac.test", j)).SetPasswordHash("fixture").SetIsEmailVerified(j%3 != 0).SetIsActive(j%4 != 0))
		}
		if _, err := c.User.CreateBulk(batch...).Save(ctx); err != nil {
			t.Fatal(err)
		}
	}
	get := func(actor *models.User, path string, partial bool, status int) string {
		t.Helper()
		req := userManagementRequest(t, router, sessions, actor, "GET", path, nil)
		if partial {
			req.Header.Set("HX-Request", "true")
			req.Header.Set("HX-Target", "div#access-list")
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s got %d want %d: %.500s", path, w.Code, status, w.Body.String())
		}
		if status == 200 && w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("access response cacheable")
		}
		if partial && status == 200 && strings.Contains(w.Body.String(), "<html") {
			t.Fatal("partial returned a full page")
		}
		return w.Body.String()
	}
	// Create a custom role and place a single account in it.
	r := c.Role.Create().SetName("Workspace reviewer").SetSlug("workspace-review").SaveX(ctx)
	p := c.Permission.Query().Where(permission.Key("posts.view")).OnlyX(ctx)
	c.RolePermission.Create().SetRoleID(r.ID).SetPermissionID(p.ID).SaveX(ctx)
	u := c.User.Query().Where(user.Email("workspace-00001@rbac.test")).OnlyX(ctx)
	c.UserRole.Create().SetUserID(u.ID).SetRoleID(r.ID).SaveX(ctx)
	for _, sort := range []string{"", "name_desc", "type", "users", "users_desc", "permissions", "permissions_desc"} {
		body := get(root, "/admin/access?sort="+sort, false, 200)
		if !strings.Contains(body, "Workspace reviewer") || strings.Contains(body, u.Email) {
			t.Fatalf("role list incorrect for sort %q", sort)
		}
	}
	if body := get(root, "/admin/access?tab=roles&type=custom&q=workspace", true, 200); !strings.Contains(body, "Workspace reviewer") || strings.Contains(body, "Legacy staff") {
		t.Fatal("role filter incorrect")
	}
	body := get(root, "/admin/access?tab=users&q=workspace-", true, 200)
	if !strings.Contains(body, "workspace-00000@rbac.test") || strings.Contains(body, "workspace-00025@rbac.test") {
		t.Fatal("first page not bounded")
	}
	body = get(root, "/admin/access?tab=users&q=workspace-&page=2", true, 200)
	if !strings.Contains(body, "workspace-00025@rbac.test") || strings.Contains(body, "workspace-00000@rbac.test") {
		t.Fatal("second page incorrect")
	}
	body = get(root, "/admin/access?tab=users&role_filter="+r.ID.String()+"&status=active", true, 200)
	if !strings.Contains(body, u.Email) || strings.Contains(body, "workspace-00002@rbac.test") {
		t.Fatal("user role/status filter incorrect")
	}
	body = get(root, "/admin/access?tab=users&user="+u.ID.String(), false, 200)
	if !strings.Contains(body, "Effective permissions") || !strings.Contains(body, "posts.view") || !strings.Contains(body, "Workspace reviewer") {
		t.Fatal("permission sources absent")
	}
	body = get(root, "/admin/access?duplicate="+r.ID.String(), false, 200)
	if !strings.Contains(body, "Workspace reviewer copy") || !strings.Contains(body, "Duplicate role") {
		t.Fatal("duplicate editor absent")
	}
	get(root, "/admin/access?role="+uuid.NewString(), false, 404)
	get(u, "/admin/access?tab=users", true, 303)
	// A non-root with workspace access still cannot read the access list or a deep link.
	adminGrant := c.Permission.Query().Where(permission.Key("admin.access")).OnlyX(ctx)
	c.RolePermission.Create().SetRoleID(r.ID).SetPermissionID(adminGrant.ID).SaveX(ctx)
	get(u, "/admin/access?tab=users", true, 303)
	get(u, "/admin/access?user="+root.ID.String(), false, 303)
}
