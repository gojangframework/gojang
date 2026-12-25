package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
)

func TestMigrationSourceRequiresBothDirections(t *testing.T) {
	for _, tc := range []struct {
		file string
		want string
	}{
		{file: "000001_initial.up.sql", want: "read down migration 1"},
		{file: "000001_initial.down.sql", want: "read up migration 1"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			src, err := iofs.New(fstest.MapFS{tc.file: &fstest.MapFile{}}, ".")
			if err != nil {
				t.Fatal(err)
			}
			defer src.Close()

			err = validateMigrationPairs(src)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("source validation returned %v, want %q", err, tc.want)
			}
		})
	}
}

func TestSQLiteMigrationBaseline(t *testing.T) {
	testMigrationBaseline(t, "sqlite://"+filepath.ToSlash(filepath.Join(t.TempDir(), "baseline.db")))
}

func TestSQLiteRollbackReportsDirtyFirstVersion(t *testing.T) {
	databaseURL := "sqlite://" + filepath.ToSlash(filepath.Join(t.TempDir(), "rollback.db"))
	if err := runMigration(databaseURL, "up"); err != nil {
		t.Fatal(err)
	}
	client, err := db.NewClient(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	user, err := client.User.Create().SetEmail("owner@example.com").SetPasswordHash("test").Save(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	pool, _, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := runMigration(databaseURL, "down"); err != nil {
		t.Fatal(err)
	}
	if err := runMigration(databaseURL, "down"); err != nil {
		t.Fatal(err)
	}
	// The dependent row prevents the baseline rollback from dropping users.
	if _, err := pool.ExecContext(t.Context(), "CREATE TABLE dependents (user_id uuid REFERENCES users(id))"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.ExecContext(t.Context(), "INSERT INTO dependents VALUES (?)", user.ID); err != nil {
		t.Fatal(err)
	}
	if err := runMigration(databaseURL, "down"); err == nil {
		t.Fatal("initial rollback succeeded despite the dependent row")
	}

	// A failed rollback to version -1 is dirty. It is different from a fresh database.
	var dirty migrate.ErrDirty
	if err := runMigration(databaseURL, "down"); !errors.As(err, &dirty) || dirty.Version != database.NilVersion {
		t.Fatalf("second rollback returned %v, want dirty version %d", err, database.NilVersion)
	}
}

func TestPostgresMigrationBaseline(t *testing.T) {
	testMigrationBaseline(t, postgresTestSchema(t))
}

func postgresTestSchema(t *testing.T) string {
	t.Helper()
	databaseURL := os.Getenv("GOJANG_TEST_POSTGRES_URL")
	if databaseURL == "" {
		t.Skip("set GOJANG_TEST_POSTGRES_URL to run the PostgreSQL integration test")
	}
	pool, _, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })

	// Scope all migration operations, including rollback, to a disposable schema.
	schemaName := "gojang_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := pool.ExecContext(t.Context(), "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec("DROP SCHEMA " + schemaName + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	query.Set("search_path", schemaName)
	u.RawQuery = query.Encode()
	return u.String()
}

func TestPostgresUpgradeFromPreviousRelease(t *testing.T) {
	previous := os.Getenv("GOJANG_TEST_PREVIOUS_MIGRATE")
	if previous == "" {
		t.Skip("set GOJANG_TEST_PREVIOUS_MIGRATE to a v0.5.0 migration binary")
	}
	databaseURL := postgresTestSchema(t)
	command := exec.CommandContext(t.Context(), previous, "up")
	command.Dir = t.TempDir()
	command.Env = append(os.Environ(), "DATABASE_URL="+databaseURL)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("migrate previous release: %v\n%s", err, output)
	}

	pool, _, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	// Seed using the previous release's columns so the fixture still works
	// when the current Ent model gains new fields.
	ctx := t.Context()
	userID, postID := uuid.New(), uuid.New()
	const email = "existing@example.com"
	const subject = "Existing post"
	if _, err := pool.ExecContext(ctx, "INSERT INTO users (id, email, password_hash, created_at, updated_at) VALUES ($1, $2, 'fixture', now(), now())", userID, email); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.ExecContext(ctx, "INSERT INTO posts (id, subject, body, user_posts, created_at, updated_at) VALUES ($1, $2, 'Existing body', $3, now(), now())", postID, subject, userID); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := runMigration(databaseURL, "up"); err != nil {
			t.Fatalf("migrate current release: %v", err)
		}
	}

	client, err := db.NewClient(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := db.CheckSchema(ctx, client); err != nil {
		t.Fatalf("upgraded schema would prevent web startup: %v", err)
	}
	post, err := client.Post.Get(ctx, postID)
	if err != nil {
		t.Fatal(err)
	}
	author, err := client.Post.QueryAuthor(post).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if post.Subject != subject || post.Body != "Existing body" || author.ID != userID || author.Email != email {
		t.Fatal("upgrade changed the existing post or its author")
	}
}

func testMigrationBaseline(t *testing.T, databaseURL string) {
	t.Helper()
	ctx := t.Context()
	pool, _, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	mustRun := func(direction string) {
		t.Helper()
		if err := runMigration(databaseURL, direction); err != nil {
			t.Fatalf("migrate %s: %v", direction, err)
		}
	}
	assertVersion := func() {
		t.Helper()
		var version int
		var dirty bool
		err := pool.QueryRowContext(ctx, "SELECT version, dirty FROM schema_migrations").Scan(&version, &dirty)
		if err != nil || version != 3 || dirty {
			t.Fatalf("migration version = %d, dirty = %v, err = %v", version, dirty, err)
		}
	}
	assertEntSchema := func() {
		t.Helper()
		client, err := db.NewClient(databaseURL)
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()

		if err := db.CheckSchema(ctx, client); err != nil {
			t.Fatalf("baseline differs from Ent schema: %v", err)
		}

		owner, err := client.User.Create().
			SetEmail(fmt.Sprintf("%s@example.com", uuid.NewString())).
			SetPasswordHash("test").
			Save(ctx)
		if err != nil {
			t.Fatal(err)
		}
		post, err := client.Post.Create().SetSubject("Smoke test").SetBody("Content").SetAuthor(owner).Save(ctx)
		if err != nil {
			t.Fatal(err)
		}
		author, err := client.Post.QueryAuthor(post).Only(ctx)
		if err != nil || author.ID != owner.ID {
			t.Fatalf("post author = %v, err = %v", author, err)
		}
		if _, err := client.AdminSetting.Create().SetKey("theme").SetValue("system").Save(ctx); err != nil {
			t.Fatal(err)
		}
	}

	mustRun("down")
	mustRun("up")
	mustRun("up")
	assertVersion()
	assertEntSchema()
	// Rehearse a 0.7 database upgrade while preserving application records.
	mustRun("down")
	var before int
	if err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts").Scan(&before); err != nil {
		t.Fatal(err)
	}
	mustRun("up")
	assertVersion()
	var after int
	if err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM posts").Scan(&after); err != nil || after != before {
		t.Fatalf("upgrade lost application rows: %d -> %d (%v)", before, after, err)
	}
	mustRun("down")
	mustRun("down")
	mustRun("down")
	for _, table := range []string{"posts", "users", "admin_settings"} {
		var count int
		if err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err == nil {
			t.Errorf("table %s still exists after rollback", table)
		}
	}
	mustRun("down")
	mustRun("up")
	assertVersion()
	assertEntSchema()
}
