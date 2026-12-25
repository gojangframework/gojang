package admin

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/gojangframework/gojang/app/gojang/models/post"
	"github.com/google/uuid"
)

func TestEntGridQueriesApplySearchFilteringAndPaginationInSQL(t *testing.T) {
	testEntGridQueries(t, "sqlite://"+filepath.ToSlash(filepath.Join(t.TempDir(), "admin.db")))
}

func TestPostgresEntGridQueries(t *testing.T) {
	databaseURL := os.Getenv("GOJANG_TEST_POSTGRES_URL")
	if databaseURL == "" {
		t.Skip("set GOJANG_TEST_POSTGRES_URL to test PostgreSQL admin queries")
	}
	pool, _, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	schema := "gojang_grid_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	t.Run("pagination and explicit ordering", func(t *testing.T) {
		testEntGridQueries(t, address.String())
	})
	var encoding string
	if err := pool.QueryRowContext(t.Context(), "SHOW server_encoding").Scan(&encoding); err != nil {
		t.Fatal(err)
	}
	t.Run("case and whitespace", func(t *testing.T) {
		testGridTextMatching(t, address.String(), encoding == "UTF8")
	})
	t.Run("advanced filters", func(t *testing.T) {
		// Existing fixture rows are cleared so counts are isolated.
		c, err := db.NewClient(address.String())
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.Post.Delete().Exec(t.Context())
		c.Close()
		if err != nil {
			t.Fatal(err)
		}
		testAdvancedGridFilters(t, address.String())
	})
}

func testEntGridQueries(t *testing.T, databaseURL string) {
	t.Helper()
	pool, dialect, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	var queries []string
	client := models.NewClient(models.Driver(entsql.OpenDB(dialect, pool)), models.Debug(),
		models.Log(func(args ...any) { queries = append(queries, fmt.Sprint(args...)) }))
	defer client.Close()
	ctx := t.Context()
	if err := db.AutoMigrate(ctx, client); err != nil {
		t.Fatal(err)
	}
	user := client.User.Create().SetEmail("test@example.com").SetPasswordHash("fixture").SaveX(ctx)
	for i := range 21 {
		client.Post.Create().SetSubject(fmt.Sprintf("Item %02d", i)).SetBody("Text 100%_ complete").SetAuthor(user).SaveX(ctx)
	}
	for _, fixture := range []struct{ subject, body string }{
		{"Item 21", "Text 100ABC complete"},
		{"Hidden item", "Text 100%_ complete"},
		{"Unrelated", "Text 100%_ complete"},
	} {
		client.Post.Create().SetSubject(fixture.subject).SetBody(fixture.body).SetAuthor(user).SaveX(ctx)
	}

	registry := NewRegistry(client)
	if err := registry.RegisterModel(ModelRegistration{
		ModelType:    &models.Post{},
		SearchFields: []string{"Subject", "Body"},
		QueryModifier: func(_ context.Context, query interface{}) interface{} {
			return query.(*models.PostQuery).Where(post.SubjectNEQ("Hidden item")).WithAuthor().Order(post.BySubject()).Unique(true)
		},
	}); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(registry, nil, client)
	req := workspaceRequest(http.MethodGet, "/admin/t/post/grid?view=grid&q=100%25_&filter_field=Subject&filter_value=ITEM&sort_field=Subject&sort_dir=desc&per_page=20&page=2", nil)
	queries = nil
	grid, err := handler.resourcePageData(req, "Post")
	if err != nil {
		t.Fatal(err)
	}
	if grid.TotalCount != 21 || len(grid.Records) != 1 {
		t.Fatalf("wanted 21 matches and 1 row on page 2, got %d matches and %d rows", grid.TotalCount, len(grid.Records))
	}
	row := grid.Records[0].(*models.Post)
	if row.Subject != "Item 00" || row.Edges.Author == nil || row.Edges.Author.ID != user.ID {
		t.Fatalf("unexpected page row: %v", row)
	}
	var sawCount, sawPage bool
	for _, query := range queries {
		if !strings.Contains(query, "INSTR(") && !strings.Contains(query, "STRPOS(") {
			continue
		}
		sawCount = sawCount || strings.Contains(query, "COUNT(")
		sawPage = sawPage || (strings.Contains(query, "ORDER BY") && strings.Contains(query, "LIMIT 20 OFFSET 20"))
	}
	if !sawCount || !sawPage {
		t.Fatalf("expected filtered SQL count and paginated SQL query, got %v", queries)
	}

	const paddedSubject = "\tpadded\u00a0"
	client.Post.Create().SetSubject(paddedSubject).SetBody("Whitespace fixture").SetAuthor(user).SaveX(ctx)
	req = workspaceRequest(http.MethodGet, "/admin/t/post/grid?filter_field=Subject&filter_op=equals&filter_value=padded", nil)
	grid, err = handler.resourcePageData(req, "Post")
	if err != nil {
		t.Fatal(err)
	}
	if grid.TotalCount != 1 || len(grid.Records) != 1 || grid.Records[0].(*models.Post).Subject != paddedSubject {
		t.Fatalf("expected only the padded subject, got %d matches and %v", grid.TotalCount, grid.Records)
	}

	// The projection contains duplicate values but each record has a unique ID.
	client.Post.Create().SetSubject("Item 00").SetBody("Another record").SetAuthor(user).SaveX(ctx)
	if err := registry.RegisterModel(ModelRegistration{
		ModelType: &models.Post{},
		QueryModifier: func(_ context.Context, query interface{}) interface{} {
			return query.(*models.PostQuery).Unique(true).Select(post.FieldSubject)
		},
	}); err != nil {
		t.Fatal(err)
	}
	req = workspaceRequest(http.MethodGet, "/admin/t/post/grid?sort_field=CreatedAt&sort_dir=desc", nil)
	grid, err = handler.resourcePageData(req, "Post")
	if err != nil {
		t.Fatal(err)
	}
	if grid.TotalCount != 26 || len(grid.Records) != 26 {
		t.Fatalf("expected 26 projected records, got %d total and %d on the page", grid.TotalCount, len(grid.Records))
	}
}

func TestSQLiteGridTextMatching(t *testing.T) {
	testGridTextMatching(t, "sqlite://"+filepath.ToSlash(filepath.Join(t.TempDir(), "text.db")), true)
}

func testGridTextMatching(t *testing.T, databaseURL string, supportsKelvinSign bool) {
	t.Helper()
	client, err := db.NewClient(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx := t.Context()
	if err := db.AutoMigrate(ctx, client); err != nil {
		t.Fatal(err)
	}
	user := client.User.Create().SetEmail("unicode@example.com").SetPasswordHash("fixture").SaveX(ctx)
	client.Post.Create().SetSubject("Éclair").SetBody("Fruit").SetAuthor(user).SaveX(ctx)
	client.Post.Create().SetSubject("\ttrimmed\u00a0").SetBody("Spaced").SetAuthor(user).SaveX(ctx)

	registry := NewRegistry(client)
	if err := registry.RegisterModel(ModelRegistration{
		ModelType: &models.Post{}, SearchFields: []string{"Subject"},
	}); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(registry, nil, client)
	type textMatchCase struct {
		name  string
		query url.Values
		want  string
	}
	cases := []textMatchCase{
		{"contains ignores Unicode case", url.Values{"filter_field": {"Subject"}, "filter_op": {"contains"}, "filter_value": {"écl"}}, "Éclair"},
		{"equals ignores Unicode case", url.Values{"filter_field": {"Subject"}, "filter_op": {"equals"}, "filter_value": {"éclair"}}, "Éclair"},
		{"equals trims whitespace", url.Values{"filter_field": {"Subject"}, "filter_op": {"equals"}, "filter_value": {"trimmed"}}, "\ttrimmed\u00a0"},
		{"search ignores Unicode case", url.Values{"q": {"écl"}}, "Éclair"},
	}
	if supportsKelvinSign {
		client.Post.Create().SetSubject("Kettle").SetBody("Kitchen").SetAuthor(user).SaveX(ctx)
		cases = append(cases, textMatchCase{"ASCII query matches a Unicode uppercase letter", url.Values{"q": {"kett"}}, "Kettle"})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := workspaceRequest(http.MethodGet, "/admin/t/post/grid?"+tc.query.Encode(), nil)
			grid, err := handler.resourcePageData(req, "Post")
			if err != nil {
				t.Fatal(err)
			}
			if grid.TotalCount != 1 || len(grid.Records) != 1 {
				t.Fatalf("expected one match, got %d total and %d on the page", grid.TotalCount, len(grid.Records))
			}
			if got := grid.Records[0].(*models.Post).Subject; got != tc.want {
				t.Fatalf("matched %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("sort uses lowercase ordering", func(t *testing.T) {
		req := workspaceRequest(http.MethodGet, "/admin/t/post/grid?sort_field=Subject&sort_dir=desc", nil)
		grid, err := handler.resourcePageData(req, "Post")
		if err != nil {
			t.Fatal(err)
		}
		if len(grid.Records) == 0 || grid.Records[0].(*models.Post).Subject != "Éclair" {
			t.Fatalf("expected Éclair first, got %v", grid.Records)
		}
	})
}

func TestGridColumnsIgnoreJSONFieldNames(t *testing.T) {
	type Post struct {
		Subject string `json:"title"`
		Custom  string `json:"subject"`
	}
	fields := extractFields(Post{}, AdminOverrides{})
	if got := fields[0].Column; got != post.FieldSubject {
		t.Errorf("Subject column = %q, want %q", got, post.FieldSubject)
	}
	if got := fields[1].Column; got != "" {
		t.Errorf("Custom field without Ent storage metadata got column %q", got)
	}
}

func TestModelRegistrationRejectsNonSearchableFields(t *testing.T) {
	registry := NewRegistry(nil)
	for _, name := range []string{"PasswordHash", "IsStaff", "Posts", "Unknown"} {
		err := registry.RegisterModel(ModelRegistration{ModelType: &models.User{}, SearchFields: []string{name}})
		if err == nil {
			t.Errorf("registered unsupported search field %q", name)
		}
	}
	if err := registry.RegisterModel(ModelRegistration{
		ModelType: &models.User{}, SearchFields: []string{"Email"}, HiddenFields: []string{"Email"},
	}); err == nil {
		t.Error("registered hidden search field")
	}
}

func TestEntSensitiveTagHidesFieldInAdmin(t *testing.T) {
	fields := extractFields(struct {
		InternalCode string `json:"-"`
	}{}, AdminOverrides{})
	if len(fields) != 1 || !fields[0].Sensitive || !fields[0].Hidden || fields[0].Filterable {
		t.Fatalf("sensitive Ent field was exposed: %+v", fields)
	}
}

func TestAdvancedGridFilters(t *testing.T) {
	testAdvancedGridFilters(t, "sqlite://"+filepath.ToSlash(filepath.Join(t.TempDir(), "advanced.db")))
}
func testAdvancedGridFilters(t *testing.T, databaseURL string) {
	client, err := db.NewClient(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx := t.Context()
	if err = db.AutoMigrate(ctx, client); err != nil {
		t.Fatal(err)
	}
	actor := client.User.Create().SetEmail("advanced@example.com").SetPasswordHash("fixture").SaveX(ctx)
	for _, v := range []struct{ subject, body string }{{"Alpha 100%_", "Keep"}, {"Alpha other", "Discard"}, {"Beta 100%_", "Keep"}} {
		client.Post.Create().SetSubject(v.subject).SetBody(v.body).SetAuthor(actor).SaveX(ctx)
	}
	registry := NewRegistry(client)
	RegisterModels(registry)
	handler := NewHandler(registry, nil, client)
	cases := []struct {
		logic             string
		fields, ops, vals []string
		count             int
	}{
		{"and", []string{"Subject", "Body"}, []string{"starts", "eq"}, []string{"ALPHA", "Keep"}, 1},
		{"or", []string{"Subject", "Body"}, []string{"ends", "eq"}, []string{"100%_", "Discard"}, 3},
		{"and", []string{"Subject"}, []string{"ends"}, []string{"very long Alpha 100%_"}, 0},
		{"and", []string{"Subject"}, []string{"in"}, []string{"alpha other, Beta 100%_"}, 2},
		{"and", []string{"CreatedAt"}, []string{"between"}, []string{"2020-01-01..2090-01-01"}, 3},
	}
	for _, tc := range cases {
		q := url.Values{"adv_logic": {tc.logic}, "adv_field": tc.fields, "adv_op": tc.ops, "adv_value": tc.vals}
		req := workspaceRequest("GET", "/admin/t/post/grid?"+q.Encode(), nil)
		g, e := handler.resourcePageData(req, "Post")
		if e != nil || g.TotalCount != tc.count {
			t.Fatalf("%v: grid=%v err=%v", tc, g, e)
		}
	}
}
