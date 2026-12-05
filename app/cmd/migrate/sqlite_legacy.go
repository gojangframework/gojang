package main

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	appassets "github.com/gojangframework/gojang/app"
)

const legacySQLiteDir = "gojang/models/migrations/sqlite-legacy/"

var legacySQLiteUpFiles = [...]string{
	"000001_create_users.up.sql",
	"000002_add_auth_tokens.up.sql",
}

func hasLegacySQLiteUsers(ctx context.Context, pool *sql.DB) (bool, error) {
	var legacy bool
	err := pool.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pragma_table_info('users')
			WHERE name = 'id' AND upper(type) = 'INTEGER' AND pk = 1
		)
	`).Scan(&legacy)
	return legacy, err
}

func upgradeLegacySQLite(ctx context.Context, pool *sql.DB) error {
	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var version int
	var dirty bool
	var historyRows int
	err = tx.QueryRowContext(ctx, "SELECT count(*), coalesce(max(version), 0), coalesce(max(dirty), 1) FROM schema_migrations").
		Scan(&historyRows, &version, &dirty)
	if err != nil {
		return fmt.Errorf("read legacy migration history: %w", err)
	}
	if historyRows != 1 || dirty || version < 1 || version > len(legacySQLiteUpFiles) {
		return fmt.Errorf("expected a clean legacy migration at version 1 or 2")
	}

	// Compare with the published schema before replacing anything. Projects
	// with their own migrations need an upgrade that also maps their data.
	want, err := legacySQLiteSchema(ctx, version)
	if err != nil {
		return err
	}
	got, err := readSQLiteSchema(ctx, tx)
	if err != nil {
		return err
	}
	if !slices.Equal(got, want) {
		return fmt.Errorf("database schema differs from the bundled legacy SQLite migrations and requires an application-specific upgrade")
	}

	if version == 1 {
		authSQL, err := appassets.FS.ReadFile(legacySQLiteDir + legacySQLiteUpFiles[1])
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(authSQL)); err != nil {
			return fmt.Errorf("apply the original auth migration: %w", err)
		}
	}
	baseline, err := appassets.FS.ReadFile("gojang/models/migrations/sqlite/000001_initial.up.sql")
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "ALTER TABLE users RENAME TO legacy_users"); err != nil {
		return fmt.Errorf("rename legacy users table: %w", err)
	}
	if _, err := tx.ExecContext(ctx, string(baseline)); err != nil {
		return fmt.Errorf("create the current schema: %w", err)
	}
	// New UUIDs are appropriate for this schema because it has no references
	// to users. Preserve every other user field, including auth token state.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash, is_active, is_staff, is_superuser,
			is_email_verified, email_verification_token, email_verification_expiry,
			password_reset_token, password_reset_expiry, created_at, updated_at, last_login)
		SELECT lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) ||
			'-4' || substr(hex(randomblob(2)), 2) ||
			'-' || substr('89ab', (random() & 3) + 1, 1) || substr(hex(randomblob(2)), 2) ||
			'-' || hex(randomblob(6))),
			email, password_hash, is_active, is_staff, is_superuser,
			is_email_verified, email_verification_token, email_verification_expiry,
			password_reset_token, password_reset_expiry, created_at, updated_at, last_login
		FROM legacy_users
	`); err != nil {
		return fmt.Errorf("copy legacy users: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE legacy_users; UPDATE schema_migrations SET version = 1, dirty = false"); err != nil {
		return fmt.Errorf("record the current migration baseline: %w", err)
	}
	return tx.Commit()
}

func legacySQLiteSchema(ctx context.Context, version int) ([]string, error) {
	reference, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	defer reference.Close()
	reference.SetMaxOpenConns(1)
	for _, name := range legacySQLiteUpFiles[:version] {
		content, err := appassets.FS.ReadFile(legacySQLiteDir + name)
		if err != nil {
			return nil, err
		}
		if _, err := reference.ExecContext(ctx, string(content)); err != nil {
			return nil, fmt.Errorf("prepare legacy schema reference: %w", err)
		}
	}
	return readSQLiteSchema(ctx, reference)
}

func readSQLiteSchema(ctx context.Context, conn interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) ([]string, error) {
	rows, err := conn.QueryContext(ctx, `
		SELECT sql FROM sqlite_schema
		WHERE name NOT GLOB 'sqlite_*' AND name <> 'schema_migrations'
			AND NOT (type = 'index' AND tbl_name = 'schema_migrations' AND name = 'version_unique')
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var schema []string
	for rows.Next() {
		var definition string
		if err := rows.Scan(&definition); err != nil {
			return nil, err
		}
		schema = append(schema, strings.Join(strings.Fields(definition), " "))
	}
	return schema, rows.Err()
}
