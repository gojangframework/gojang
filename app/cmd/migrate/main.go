package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"entgo.io/ent/dialect"
	appassets "github.com/gojangframework/gojang/app"
	"github.com/gojangframework/gojang/app/gojang/config"
	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down" && os.Args[1] != "upgrade-legacy-sqlite") {
		fmt.Fprintln(os.Stderr, "Usage: migrate <up|down|upgrade-legacy-sqlite>")
		os.Exit(1)
	}

	databaseURL, err := config.LoadDatabaseURL()
	if err != nil {
		log.Fatal(err)
	}
	if err := runMigration(databaseURL, os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func runMigration(databaseURL, command string) error {
	pool, dialectName, err := db.Open(databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if command == "upgrade-legacy-sqlite" {
		if dialectName != dialect.SQLite {
			return fmt.Errorf("upgrade-legacy-sqlite requires a SQLite database")
		}
		if err := upgradeLegacySQLite(context.Background(), pool); err != nil {
			return fmt.Errorf("upgrade legacy SQLite: %w", err)
		}
		fmt.Println("Legacy SQLite users upgraded to the current schema")
		return nil
	}

	name := dialectName
	if dialectName == dialect.SQLite {
		name = "sqlite"
	}
	src, err := iofs.New(appassets.FS, "gojang/models/migrations/"+name)
	if err != nil {
		return fmt.Errorf("open %s migration source: %w", name, err)
	}
	defer src.Close()
	if err := validateMigrationPairs(src); err != nil {
		return fmt.Errorf("validate %s migrations: %w", name, err)
	}

	var driver database.Driver
	switch dialectName {
	case dialect.SQLite:
		driver, err = sqlite.WithInstance(pool, &sqlite.Config{})
	case dialect.Postgres:
		// PostgreSQL migrations hold a dedicated connection for advisory locks.
		ctx := context.Background()
		conn, connErr := pool.Conn(ctx)
		if connErr != nil {
			return fmt.Errorf("open PostgreSQL migration connection: %w", connErr)
		}
		defer conn.Close()
		driver, err = postgres.WithConnection(ctx, conn, &postgres.Config{})
	default:
		return fmt.Errorf("unsupported migration dialect %q", dialectName)
	}
	if err != nil {
		return fmt.Errorf("initialize %s migration driver: %w", name, err)
	}
	if dialectName == dialect.SQLite {
		version, dirty, err := driver.Version()
		if err != nil {
			return fmt.Errorf("read SQLite migration version: %w", err)
		}
		if !dirty && (version == 1 || version == 2) {
			legacy, err := hasLegacySQLiteUsers(context.Background(), pool)
			if err != nil {
				return fmt.Errorf("inspect SQLite users table: %w", err)
			}
			if legacy {
				return fmt.Errorf("run migrate upgrade-legacy-sqlite on a backed-up database to convert legacy integer user IDs")
			}
		}
	}

	m, err := migrate.NewWithInstance("iofs", src, name, driver)
	if err != nil {
		return fmt.Errorf("create migration runner: %w", err)
	}

	switch command {
	case "up":
		switch err := m.Up(); {
		case err == nil:
			fmt.Println("✅ All migrations applied successfully")
		case errors.Is(err, migrate.ErrNoChange):
			fmt.Println("✅ No pending migrations")
		default:
			return fmt.Errorf("apply migrations: %w", err)
		}
	case "down":
		switch err := m.Steps(-1); {
		case err == nil:
			fmt.Println("✅ Last migration rolled back successfully")
		case err == fs.ErrNotExist:
			// Steps returns this exact sentinel for a clean database at version -1.
			// Missing migration files return a wrapped error and still fail.
			fmt.Println("⚠️  No migrations to rollback (database is empty)")
		case errors.Is(err, migrate.ErrNoChange):
			fmt.Println("⚠️  No migrations to rollback")
		default:
			return fmt.Errorf("roll back migration: %w", err)
		}
	default:
		return fmt.Errorf("unknown migration command %q", command)
	}
	return nil
}

func validateMigrationPairs(src source.Driver) error {
	version, err := src.First()
	if err != nil {
		return fmt.Errorf("find initial migration: %w", err)
	}
	for {
		up, _, err := src.ReadUp(version)
		if err != nil {
			return fmt.Errorf("read up migration %d: %w", version, err)
		}
		if err := up.Close(); err != nil {
			return err
		}
		down, _, err := src.ReadDown(version)
		if err != nil {
			return fmt.Errorf("read down migration %d: %w", version, err)
		}
		if err := down.Close(); err != nil {
			return err
		}
		version, err = src.Next(version)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			return fmt.Errorf("find next migration: %w", err)
		}
	}
}
