package main

import (
	"bytes"
	"encoding/csv"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/adminsavedview"
	"github.com/gojangframework/gojang/app/gojang/models/post"
	"github.com/gojangframework/gojang/app/gojang/models/role"
)

var operationToken = regexp.MustCompile(`name="token" value="([^"]+)"`)

func TestWorkspaceDataOperations(t *testing.T) {
	testWorkspaceDataOperations(t, newAuthorizationClient(t))
}
func TestPostgresWorkspaceDataOperations(t *testing.T) {
	testWorkspaceDataOperations(t, postgresAuthorizationClient(t))
}
func testWorkspaceDataOperations(t *testing.T, c *models.Client) {
	ctx := t.Context()
	router, sessions := newAuthorizationRouter(t, c)
	root := addManagedUser(t, c, "workspace-root@example.com", true, true)
	other := addManagedUser(t, c, "workspace-other@example.com", true, true)
	reader := c.User.Create().SetEmail("workspace-reader@example.com").SetPasswordHash("fixture").SetIsEmailVerified(true).SaveX(ctx)
	send := func(actor *models.User, method, path string, form url.Values, status int) *httptest.ResponseRecorder {
		req := userManagementRequest(t, router, sessions, actor, method, path, form)
		req.Header.Del("HX-Request")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d: %.600s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	token := func(w *httptest.ResponseRecorder) string {
		t.Helper()
		m := operationToken.FindStringSubmatch(w.Body.String())
		if len(m) != 2 {
			t.Fatalf("preview token missing: %.600s", w.Body.String())
		}
		return m[1]
	}
	base := "/admin/t/post"
	p1 := c.Post.Create().SetSubject("Alpha").SetBody("=SUM(1,2)").SetAuthor(root).SaveX(ctx)
	p2 := c.Post.Create().SetSubject("Beta").SetBody("Keep").SetAuthor(root).SaveX(ctx)
	q := url.Values{"view": {"grid"}, "adv_logic": {"and"}, "adv_field": {"Subject", "Body"}, "adv_op": {"starts", "contains"}, "adv_value": {"Al", "SUM"}}
	grid := base + "?" + q.Encode()
	send(root, "POST", base+"/views?"+q.Encode(), url.Values{"action": {"create"}, "name": {"Test filter"}}, 303)
	view := c.AdminSavedView.Query().Where(adminsavedview.UserID(root.ID)).OnlyX(ctx)
	send(root, "GET", base+"?saved_view="+view.ID.String(), nil, 303)
	send(other, "GET", base+"?saved_view="+view.ID.String(), nil, 404)
	send(other, "POST", base+"/views", url.Values{"action": {"delete"}, "id": {view.ID.String()}}, 404)
	send(root, "POST", base+"/views", url.Values{"action": {"default"}, "id": {view.ID.String()}}, 303)
	if got := send(root, "GET", base, nil, 303).Header().Get("Location"); !strings.Contains(got, "adv_field") {
		t.Fatal(got)
	}
	send(root, "GET", "/admin/t/adminsavedview/grid", nil, 404)
	send(root, "GET", base+"?adv_field=PasswordHash&adv_op=eq&adv_value=x", nil, 404)
	send(root, "GET", grid, nil, 200)
	out := send(root, "POST", base+"/export/csv?"+q.Encode(), url.Values{"scope": {"all"}, "columns": {"Subject", "Body"}}, 200)
	if got := out.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Fatalf("expected downloadable media type, got %q", got)
	}
	if got := out.Header().Get("Content-Disposition"); got != `attachment; filename="post.csv"` {
		t.Fatalf("expected CSV attachment, got %q", got)
	}
	records, err := csv.NewReader(strings.NewReader(out.Body.String())).ReadAll()
	if err != nil || len(records) != 2 || records[1][0] != "Alpha" || records[1][1] != "'=SUM(1,2)" {
		t.Fatalf("unexpected CSV: %v %v", records, err)
	}
	out = send(root, "POST", base+"/export/csv", url.Values{"scope": {"selected"}, "ids": {p2.ID.String()}, "columns": {"Subject"}}, 200)
	if !strings.Contains(out.Body.String(), "Beta") || strings.Contains(out.Body.String(), "Alpha") {
		t.Fatal(out.Body.String())
	}
	related := url.Values{"related_from": {"User"}, "related_field": {"Posts"}, "related_id": {root.ID.String()}}
	out = send(root, "POST", base+"/export/csv?"+related.Encode(), url.Values{"scope": {"selected"}, "ids": {p2.ID.String()}, "columns": {"Subject"}}, 200)
	if !strings.Contains(out.Body.String(), "Beta") {
		t.Fatal(out.Body.String())
	}
	send(root, "POST", base+"/export/csv", url.Values{"scope": {"all"}, "columns": {"Author"}}, 422)
	send(root, "POST", base+"/bulk/preview", url.Values{"action": {"delete"}, "ids": {p1.ID.String(), p1.ID.String()}}, 422)
	preview := token(send(root, "POST", base+"/bulk/preview", url.Values{"action": {"update"}, "field": {"Subject"}, "value": {"Changed"}, "ids": {p1.ID.String(), p2.ID.String()}}, 200))
	send(other, "POST", base+"/operations/execute", url.Values{"token": {preview}}, 409)
	send(root, "POST", base+"/operations/execute", url.Values{"token": {preview}}, 200)
	send(root, "POST", base+"/operations/execute", url.Values{"token": {preview}}, 409)
	if count := c.Post.Query().Where(post.Subject("Changed")).CountX(ctx); count != 2 {
		t.Fatal(count)
	}
	preview = token(send(root, "POST", base+"/bulk/preview?view=grid", url.Values{"action": {"delete"}, "bulk_scope": {"all"}}, 200))
	c.Post.Create().SetSubject("New").SetBody("New").SetAuthor(root).SaveX(ctx)
	send(root, "POST", base+"/operations/execute", url.Values{"token": {preview}}, 422)
	if count := c.Post.Query().CountX(ctx); count != 3 {
		t.Fatal("stale selection mutated data")
	}
	// CSV import executes the Post author hook inside the same transaction.
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	f, err := writer.CreateFormFile("file", "fixture.csv")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte("Subject,Body\nImported,Content\n"))
	writer.Close()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, base+"/import/preview?view=grid", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.AddCookie(authorizationCookie(t, sessions, root))
	addAuthorizationCSRF(t, router, req)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	preview = token(w)
	if c.Post.Query().Where(post.Subject("Imported")).ExistX(ctx) {
		t.Fatal("preview mutated data")
	}
	send(root, "POST", base+"/operations/execute", url.Values{"token": {preview}}, 200)
	imported := c.Post.Query().Where(post.Subject("Imported")).WithAuthor().OnlyX(ctx)
	if imported.Edges.Author.ID != root.ID {
		t.Fatal("author hook bypassed")
	}
	// Distinct export and bulk grants are required even with ordinary CRUD.
	send(root, "POST", "/admin/access", url.Values{"action": {"create"}, "name": {"Data reader"}, "grant": {"admin.access", "posts.view", "posts.create", "posts.update", "posts.delete"}}, 303)
	rr := c.Role.Query().Where(role.Name("Data reader")).OnlyX(ctx)
	send(root, "POST", "/admin/access", url.Values{"action": {"assign"}, "user": {reader.ID.String()}, "role": {rr.ID.String()}}, 303)
	send(reader, "GET", base+"?view=grid", nil, 200)
	send(reader, "POST", base+"/export/csv", url.Values{"scope": {"all"}}, 403)
	send(reader, "POST", base+"/bulk/preview", url.Values{"action": {"delete"}, "ids": {p1.ID.String()}}, 403)
	send(reader, "GET", base+"/import/template", nil, 403)
}
