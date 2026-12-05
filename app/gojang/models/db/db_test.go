package db

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	"github.com/gojangframework/gojang/app/gojang/models"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestSQLiteSettingsOnEveryConnection(t *testing.T) {
	ctx := t.Context()
	pool, dialectName, err := Open("sqlite://file:settings?mode=memory&cache=shared&_fk=0")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if dialectName != dialect.SQLite {
		t.Fatalf("Ent dialect = %q, want %q", dialectName, dialect.SQLite)
	}

	first, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	if _, err := first.ExecContext(ctx, `
		CREATE TABLE parents (id INTEGER PRIMARY KEY);
		CREATE TABLE children (parent_id INTEGER REFERENCES parents(id));
		INSERT INTO parents VALUES (1);
	`); err != nil {
		t.Fatal(err)
	}
	for _, conn := range []*sql.Conn{first, second} {
		for pragma, want := range map[string]int{"foreign_keys": 1, "busy_timeout": 5000, "synchronous": 1} {
			var got int
			if err := conn.QueryRowContext(ctx, "PRAGMA "+pragma).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("PRAGMA %s = %d, want %d", pragma, got, want)
			}
		}
		_, err := conn.ExecContext(ctx, "INSERT INTO children VALUES (2)")
		var sqliteErr *sqlite.Error
		if !errors.As(err, &sqliteErr) || sqliteErr.Code() != sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY {
			t.Fatalf("invalid relation returned %v, want a foreign key constraint error", err)
		}
	}
	if _, err := second.ExecContext(ctx, "INSERT INTO children VALUES (1)"); err != nil {
		t.Fatalf("second connection cannot see first connection's parent: %v", err)
	}
}

func TestSQLitePersistsEntDataAcrossReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "gojang app.db")
	databaseURL := "sqlite://" + filepath.ToSlash(path) + "?_busy_timeout=123"
	client := newSQLiteTestClient(t, databaseURL)
	if err := AutoMigrate(ctx, client); err != nil {
		t.Fatal(err)
	}
	expiry := time.Date(2027, 1, 2, 3, 4, 5, 123456789, time.FixedZone("example", -5*60*60))
	created, err := client.User.Create().
		SetEmail("owner@example.com").
		SetPasswordHash("test").
		SetEmailVerificationExpiry(expiry).
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("SQLite did not create the expected file: %v", err)
	}

	reopened := newSQLiteTestClient(t, databaseURL)
	if err := AutoMigrate(ctx, reopened); err != nil {
		t.Fatal(err)
	}
	got, err := reopened.User.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != created.Email || got.EmailVerificationExpiry == nil || !got.EmailVerificationExpiry.Equal(expiry) {
		t.Fatalf("after reopening, got email %q and expiry %v, want %q and %v", got.Email, got.EmailVerificationExpiry, created.Email, expiry)
	}

	pool, _, err := Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var timeout int
	if err := pool.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&timeout); err != nil || timeout != 123 {
		t.Fatalf("configured busy timeout = %d, err = %v", timeout, err)
	}
}

func TestSQLiteFileURIHonorsReadOnlyMode(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "read only.db"))
	pool, _, err := Open("sqlite://" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.ExecContext(t.Context(), "CREATE TABLE records (id INTEGER)"); err != nil {
		t.Fatal(err)
	}

	readOnly, _, err := Open("sqlite://file:" + path + "?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close()
	var count int
	if err := readOnly.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM records").Scan(&count); err != nil {
		t.Fatal(err)
	}
	_, err = readOnly.ExecContext(t.Context(), "INSERT INTO records VALUES (1)")
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr.Code() != sqlite3.SQLITE_READONLY {
		t.Fatalf("write returned %v, want SQLITE_READONLY", err)
	}
}

func TestCheckSchemaDoesNotApplyPendingChanges(t *testing.T) {
	ctx := t.Context()
	client := newSQLiteTestClient(t, "sqlite://file:schema_check?mode=memory&cache=shared")
	if err := CheckSchema(ctx, client); err == nil {
		t.Fatal("schema check accepted a database before its schema was created")
	}
	// A second check must still find pending changes.
	if err := CheckSchema(ctx, client); err == nil {
		t.Fatal("schema check applied pending SQL")
	}
	if err := AutoMigrate(ctx, client); err != nil {
		t.Fatal(err)
	}
	if err := CheckSchema(ctx, client); err != nil {
		t.Fatalf("schema check rejected the current schema: %v", err)
	}
}

func TestSQLiteRejectsMalformedDatabaseURL(t *testing.T) {
	for _, value := range []string{
		"sqlite",
		"sqlite://",
		"sqlite://file:",
		"sqlite://example.db?mode=%",
		"sqlite://example.db?mode=ro",
		"sqlite://:memory:",
		"sqlite://file:unshared?mode=memory",
		"sqlite://file:unshared?mode=memory&cache=shared&cache=private",
		"sqlite://file:example.db?mode=ro&mode=rw",
		"other://example.db",
	} {
		t.Run(value, func(t *testing.T) {
			pool, _, err := Open(value)
			if err == nil {
				pool.Close()
				t.Fatalf("Open(%q) succeeded", value)
			}
		})
	}
}

func newSQLiteTestClient(t *testing.T, databaseURL string) *models.Client {
	t.Helper()
	client, err := NewClient(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}
