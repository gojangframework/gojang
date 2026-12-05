package main

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appassets "github.com/gojangframework/gojang/app"
	"github.com/gojangframework/gojang/app/gojang/models/db"
)

func TestUpgradeLegacySQLite(t *testing.T) {
	for _, version := range []int{1, 2} {
		t.Run(fmt.Sprintf("version_%d", version), func(t *testing.T) {
			databaseURL, pool := openLegacySQLiteFixture(t, version)
			ctx := t.Context()
			for _, command := range []string{"up", "down"} {
				if err := runMigration(databaseURL, command); err == nil || !strings.Contains(err.Error(), "upgrade-legacy-sqlite") {
					t.Fatalf("migrate %s returned %v, want legacy upgrade guidance", command, err)
				}
			}
			if version == 2 {
				_, err := pool.ExecContext(ctx, `UPDATE users SET
					email_verification_token = 'verify', email_verification_expiry = '2026-12-05 16:00:00',
					password_reset_token = 'reset', password_reset_expiry = '2026-12-05 17:00:00'`)
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := runMigration(databaseURL, "upgrade-legacy-sqlite"); err != nil {
				t.Fatal(err)
			}
			if err := runMigration(databaseURL, "up"); err != nil {
				t.Fatal(err)
			}
			client, err := db.NewClient(databaseURL)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			if err := db.CheckSchema(ctx, client); err != nil {
				t.Fatal(err)
			}
			user, err := client.User.Query().Only(ctx)
			if err != nil {
				t.Fatal(err)
			}
			wantCreated := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
			if user.ID.Version() != 4 || user.Email != "legacy@example.com" || user.PasswordHash != "hash" ||
				!user.IsActive || !user.IsStaff || !user.IsSuperuser || user.IsEmailVerified != (version == 1) ||
				!user.CreatedAt.Equal(wantCreated) || !user.UpdatedAt.Equal(wantCreated.Add(time.Hour)) ||
				user.LastLogin == nil || !user.LastLogin.Equal(wantCreated.Add(2*time.Hour)) {
				t.Fatal("upgraded account lost its identity, profile, or timestamps")
			}
			if version == 2 && (user.EmailVerificationToken == nil || *user.EmailVerificationToken != "verify" ||
				user.PasswordResetToken == nil || *user.PasswordResetToken != "reset" ||
				user.EmailVerificationExpiry == nil || !user.EmailVerificationExpiry.Equal(wantCreated.Add(4*time.Hour)) ||
				user.PasswordResetExpiry == nil || !user.PasswordResetExpiry.Equal(wantCreated.Add(5*time.Hour))) {
				t.Fatal("upgraded account lost verification or reset state")
			}
			if _, err := client.Post.Create().SetAuthor(user).SetSubject("A new post").SetBody("Content").Save(ctx); err != nil {
				t.Fatal(err)
			}
			if err := runMigration(databaseURL, "upgrade-legacy-sqlite"); err == nil {
				t.Fatal("upgraded database was accepted a second time")
			}
			after, err := client.User.Query().Only(ctx)
			if err != nil || after.ID != user.ID {
				t.Fatal("a repeated upgrade changed the account")
			}
		})
	}
}

func TestUpgradeLegacySQLiteRejectsCustomizedAndDirtyDatabases(t *testing.T) {
	for _, tc := range []struct {
		name, change, want string
	}{
		{"custom_ddl", "CREATE TABLE custom (id INTEGER PRIMARY KEY)", "differs from the bundled"},
		{"dirty_history", "UPDATE schema_migrations SET dirty = true", "expected a clean legacy migration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			databaseURL, pool := openLegacySQLiteFixture(t, 2)
			if _, err := pool.ExecContext(t.Context(), tc.change); err != nil {
				t.Fatal(err)
			}
			if err := runMigration(databaseURL, "upgrade-legacy-sqlite"); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("upgrade returned %v, want %q", err, tc.want)
			}
			var id, version int
			err := pool.QueryRowContext(t.Context(), "SELECT id, version FROM users CROSS JOIN schema_migrations").Scan(&id, &version)
			if err != nil || id != 42 || version != 2 {
				t.Fatalf("refused upgrade changed legacy data: id=%d version=%d err=%v", id, version, err)
			}
		})
	}
}

func openLegacySQLiteFixture(t *testing.T, version int) (string, *sql.DB) {
	t.Helper()
	databaseURL := "sqlite://" + filepath.ToSlash(filepath.Join(t.TempDir(), "legacy.db"))
	pool, _, err := db.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	for _, name := range legacySQLiteUpFiles[:version] {
		content, err := appassets.FS.ReadFile(legacySQLiteDir + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.ExecContext(t.Context(), string(content)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.ExecContext(t.Context(), `CREATE TABLE schema_migrations (version uint64, dirty bool);
		CREATE UNIQUE INDEX version_unique ON schema_migrations (version)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.ExecContext(t.Context(), "INSERT INTO schema_migrations VALUES (?, false)", version); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.ExecContext(t.Context(), `INSERT INTO users
		(id, email, password_hash, is_staff, is_superuser, created_at, updated_at, last_login)
		VALUES (42, 'legacy@example.com', 'hash', true, true,
		'2026-12-05 12:00:00', '2026-12-05 13:00:00', '2026-12-05 14:00:00')`); err != nil {
		t.Fatal(err)
	}
	return databaseURL, pool
}
