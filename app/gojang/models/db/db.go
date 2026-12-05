package db

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/gojangframework/gojang/app/gojang/models"
	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

// Open creates a SQL connection pool and returns its Ent dialect.
func Open(databaseURL string) (*sql.DB, string, error) {
	var driverName, dialectName, dsn string
	scheme, address, ok := strings.Cut(databaseURL, "://")
	if !ok {
		return nil, "", fmt.Errorf("missing database URL scheme separator")
	}
	switch scheme {
	case "sqlite":
		var err error
		dsn, err = sqliteDSN(address)
		if err != nil {
			return nil, "", err
		}
		driverName, dialectName = "sqlite", dialect.SQLite
	case "postgres":
		driverName, dialectName, dsn = "postgres", dialect.Postgres, databaseURL
	default:
		return nil, "", fmt.Errorf("unsupported database URL scheme")
	}

	pool, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, "", fmt.Errorf("open %s database: %w", driverName, err)
	}
	return pool, dialectName, nil
}

func sqliteDSN(address string) (string, error) {
	path, query, _ := strings.Cut(address, "?")
	if path == "" || path == "file:" {
		return "", fmt.Errorf("SQLite database path is required")
	}
	options, err := url.ParseQuery(query)
	if err != nil {
		return "", fmt.Errorf("invalid SQLite database query: %w", err)
	}

	isURI := strings.HasPrefix(path, "file:")
	for _, key := range []string{"cache", "immutable", "mode", "modeof", "nolock", "psow"} {
		values := options[key]
		if len(values) > 1 {
			return "", fmt.Errorf("SQLite option %q must appear at most once", key)
		}
		if len(values) == 1 && !isURI {
			return "", fmt.Errorf("SQLite option %q requires a file: URI", key)
		}
	}

	// A private in-memory database belongs to one connection, so the pool
	// would see a different database every time it opens another connection.
	if path == ":memory:" || ((path == "file::memory:" || options.Get("mode") == "memory") && options.Get("cache") != "shared") {
		return "", fmt.Errorf("in-memory SQLite requires a file: URI with cache=shared")
	}

	// The driver applies these settings to every connection in the pool.
	// _fk takes precedence over its long form and over raw PRAGMAs.
	options.Set("_fk", "1")
	options.Set("_time_format", "sqlite")
	options.Del("_time_integer_format")
	if !options.Has("_busy_timeout") && !options.Has("_timeout") {
		options.Set("_busy_timeout", "5000")
	}
	if !options.Has("_synchronous") && !options.Has("_sync") {
		options.Set("_synchronous", "NORMAL")
	}
	return path + "?" + options.Encode(), nil
}

// NewClient creates an Ent client from a database URL.
func NewClient(databaseURL string) (*models.Client, error) {
	pool, dialectName, err := Open(databaseURL)
	if err != nil {
		return nil, err
	}

	return models.NewClient(models.Driver(entsql.OpenDB(dialectName, pool))), nil
}

// CheckSchema verifies that Ent has no pending schema changes without applying them.
func CheckSchema(ctx context.Context, client *models.Client) error {
	var pending bytes.Buffer
	if err := client.Schema.WriteTo(ctx, &pending); err != nil {
		return fmt.Errorf("inspect database schema: %w", err)
	}
	if strings.TrimSpace(pending.String()) != "" {
		return fmt.Errorf("database schema is out of date; apply the versioned migrations before starting the app")
	}
	return nil
}

// AutoMigrate runs automatic migrations (creates or updates tables).
func AutoMigrate(ctx context.Context, client *models.Client) error {
	if err := client.Schema.Create(ctx); err != nil {
		return fmt.Errorf("failed creating schema resources: %w", err)
	}
	return nil
}
