package admin

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	testEntGridQueries(t, address.String())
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
			return query.(*models.PostQuery).Where(post.SubjectNEQ("Hidden item")).WithAuthor()
		},
	}); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(registry, nil, client)
	req := httptest.NewRequest(http.MethodGet, "/admin/t/post/grid?view=grid&q=100%25_&filter_field=Subject&filter_value=ITEM&sort_field=Subject&sort_dir=desc&per_page=20&page=2", nil)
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
		if !strings.Contains(query, "LIKE") {
			continue
		}
		sawCount = sawCount || strings.Contains(query, "COUNT(")
		sawPage = sawPage || (strings.Contains(query, "ORDER BY") && strings.Contains(query, "LIMIT 20 OFFSET 20"))
	}
	if !sawCount || !sawPage {
		t.Fatalf("expected filtered SQL count and paginated SQL query, got %v", queries)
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
