# Taskfile Commands Guide

This guide provides documentation for the Taskfile commands available in the Gojang framework. Task is a cross-platform task runner and build tool that replaces Make.

## Prerequisites

Use Go 1.26 or newer. Task sets `CGO_ENABLED=0` for builds, development, regular
tests, migrations, and seeding. For direct Go commands, use `export CGO_ENABLED=0`
in Bash or `$env:CGO_ENABLED = '0'` in PowerShell.

Install Task (if not already installed):

**macOS/Linux:**
```bash
go install github.com/go-task/task/v3/cmd/task@latest
```

Or using Homebrew:
```bash
brew install go-task
```

**Windows:**
```bash
go install github.com/go-task/task/v3/cmd/task@latest
```

Or using Chocolatey:
```bash
choco install go-task
```

## Available Commands

Run `task --list` to see all available tasks.

---

## Permission catalog

Run `task permissions-list` to inspect keys. After versioned migrations,
`task permissions-check` previews changes and exits nonzero on drift or error.
Review the [upgrade procedure](authorization.md), apply `task permissions-sync`
and verify with another check before starting web processes.

## Database Migration Commands

Choose one schema workflow per new database. Use `AUTO_MIGRATE=true` (the default)
to let Ent create and update the schema at web startup. For versioned SQL, set
`AUTO_MIGRATE=false` and run `task migrate` before starting the web server or
seeding the admin. SQLite and PostgreSQL each have a baseline that matches the
current Ent schema. See the [migration command guide](../app/cmd/migrate/README.md)
for connection examples.

For databases initialized with the bundled legacy SQLite migrations, follow the
[legacy SQLite upgrade instructions](../app/cmd/migrate/README.md#upgrade-a-database-created-by-the-legacy-sqlite-migrations)
before running `task migrate`.

### task migrate

Applies all pending database migrations.

**Usage:**
```bash
task migrate
```

**Output:**
- `✅ All migrations applied successfully` - All pending migrations were applied
- `✅ No pending migrations` - Database is already up to date

**Example:**
```bash
$ task migrate
task: [migrate] go run ./app/cmd/migrate up
✅ All migrations applied successfully
```

---

### task migrate-down

Rolls back the last applied migration.

**Usage:**
```bash
task migrate-down
```

**Output:**
- `✅ Last migration rolled back successfully` - Migration was rolled back
- `⚠️  No migrations to rollback` - No migrations to rollback
- `⚠️  No migrations to rollback (database is empty)` - Database has no migration history

**Example:**
```bash
$ task migrate-down
task: [migrate-down] go run ./app/cmd/migrate down
✅ Last migration rolled back successfully
```

**Warning:** Use with caution in production environments. This will drop tables and lose data.

---

### task migrate-create

Creates an up and down SQL file in the selected database dialect's directory.
Install the standalone `migrate` command first. Its `create` command needs no
database build tags.

```bash
go install github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0
task migrate-create name=add_products
task migrate-create name=add_products dialect=postgres
```

SQLite is the default dialect. The files go under
`app/gojang/models/migrations/sqlite/` or `app/gojang/models/migrations/postgres/`.
Write SQL for the selected backend and match the generated Ent schema. Commit
both migration files and test applying and rolling them back on a development
database managed by versioned SQL.

---

## Other Development Commands

### task dev
Run server with live reload (requires Air).

```bash
task dev
```

### task build
Build the web binary.

```bash
task build
```

### task test
Run tests.

```bash
task test
```

### task test-ui

Run the HTMX browser suite on Chromium, Firefox, and WebKit. Install the
test dependencies and browser binaries on first use.

```bash
npm ci
npx playwright install
task test-ui
```

The fixture uses a disposable SQLite database and stubs email and reCAPTCHA.
Use `npm run test:ui -- --project=chromium` for a focused run after setting
`CGO_ENABLED=0` in your shell.

### task seed
Seed database with initial admin login.

```bash
task seed
```

### task schema-gen
Generate Ent code after schema changes.

```bash
task schema-gen
```

### task clean
Clean build artifacts and generated files.

```bash
task clean
```

### task run
Build and run the server.

```bash
task run
```

---

## Versioned Migration Workflow

1. Update `app/schema/`, run `task schema-gen`, and generate a migration pair for each backend your app supports.
2. Write and review the SQL. Follow the existing initial migration for that dialect, including UUIDs and indexes.
3. Run `task migrate` against a fresh or already versioned test database. Test `task migrate-down` and then reapply.
4. Back up the target database before deployment. Apply `task migrate` and `task permissions-sync` once before starting the new web processes with `AUTO_MIGRATE=false`.

Keep applied migration files stable. Commit a new pair for each subsequent schema change.
For SQLite backups you can optionally use the standalone `sqlite3` shell with
`sqlite3 app.db ".backup backup.db"`. PostgreSQL has `pg_dump`.

### Inspecting a migration version

For version or dirty-state inspection, install the standalone migration CLI
with the relevant pure Go drivers. The build tags are `sqlite` and `postgres`.

```bash
go install -tags 'sqlite postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.0
migrate -path app/gojang/models/migrations/sqlite -database "sqlite://app.db" version
```

Use the `postgres` directory and PostgreSQL URL for a PostgreSQL database. If
a database is marked dirty, inspect and repair the schema before using the CLI's
`force VERSION` command. `force` sets the recorded version without running SQL.

---

## Related Documentation

- [Creating Data Models](./creating-data-models.md)
- [Deployment Guide](./deployment-guide.md)
- [Quick Start Guide](./quick-start-data-model.md)

---

For more information about Task, visit [taskfile.dev](https://taskfile.dev/).

For a 0.7 to 0.8 versioned upgrade, `task migrate` applies migration 000003
for private saved views. Review `task permissions-check`, apply
`task permissions-sync`, and check again before starting the server.
See [workspace upgrade notes](admin-workspace.md#upgrade-and-verify).
