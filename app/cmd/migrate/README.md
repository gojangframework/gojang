# Database Migration Command

For v0.7, follow SQL migration 2 with `task permissions-sync` before serving requests. See [upgrade and rollback](../../../docs/authorization.md). Rolling back migration 2 drops role data.

The command applies versioned SQL to SQLite or PostgreSQL using golang-migrate.
It reads `DATABASE_URL` from the environment or `.env` and embeds the SQL migrations
in the binary. Migration jobs only need database configuration. SQLite uses
`modernc.org/sqlite` through golang-migrate's `database/sqlite` adapter. Go 1.26.0
or newer can build the migration command without a C compiler.

## Usage

```bash
task migrate
task migrate-down
```

Run the command directly with `go run ./app/cmd/migrate up` or
`go run ./app/cmd/migrate down` after setting `CGO_ENABLED=0` in your shell.
`down` reverses the latest migration and may remove data.

## Database URLs

| Backend | Example |
|---------|---------|
| SQLite relative file | `sqlite://./dev.db` |
| SQLite Linux or macOS absolute file | `sqlite:///var/lib/gojang/app.db` |
| SQLite Windows absolute file | `sqlite://C:/Projects/My App/dev.db` |
| SQLite shared test database | `sqlite://file:example?mode=memory&cache=shared` |
| PostgreSQL | `postgres://user:password@localhost:5432/gojang?sslmode=disable` |

For SQLite URI options such as `mode` or `cache`, include `file:` after
`sqlite://` and specify each URI option once. Use `cache=shared` for in-memory
databases so every pooled connection sees the same data. Gojang enables foreign
keys on each connection and writes SQLite timestamps with fractional seconds
and a numeric offset. The default busy timeout is 5,000 milliseconds and
synchronous mode is `NORMAL`. See the
[modernc driver documentation](https://pkg.go.dev/modernc.org/sqlite@v1.64.0#Driver.Open)
for driver options.

## Migration files

Choose a schema workflow when configuring a new database. Startup migration
uses Ent by default. For versioned SQL, set `AUTO_MIGRATE=false` and apply
migrations before starting the web server or seeding the first admin. With
`AUTO_MIGRATE=false`, the web server checks the schema before serving requests.

The bundled SQL baselines target fresh databases. If your app already has its own
versioned migrations, keep its applied files and migration history. Back up the
database before making schema changes.

### Upgrade a database created by the legacy SQLite migrations

If the database uses stock SQLite migration version 1 or 2 from Gojang v0.3.3,
stop the app and back up the database. Set `DATABASE_URL` to the database you
intend to upgrade, set `CGO_ENABLED=0`, and run:

```bash
go run ./app/cmd/migrate upgrade-legacy-sqlite
go run ./app/cmd/migrate up
```

The upgrade assigns UUIDs to users, preserves their account data, and records
version 1 of the current SQLite migration history. Version 1 legacy accounts
receive the original verification defaults from the version 2 auth migration.
The upgrade rejects dirty histories and custom schemas. Test it on a copy before
using it on the deployment database. To return to the legacy schema, restore the
backup. The regular `down` command reverses the current baseline and drops its tables.

### Current migration directories

The CLI selects `app/gojang/models/migrations/sqlite/` or
`app/gojang/models/migrations/postgres/` from the configured database.
Each directory starts with an initial migration followed by versioned schema changes and
uses the `schema_migrations` table to record applied versions.

Use `task migrate-create name=add_products` for SQLite or
`task migrate-create name=add_products dialect=postgres` for PostgreSQL. Edit
both the up and down SQL files. The command checks that every migration has
both files before it runs. SQLite migrations run inside a transaction supplied
by golang-migrate, so omit explicit transaction statements. A failed migration
can leave the version marked dirty, which blocks subsequent runs until repaired.

See the [Taskfile guide](../../../docs/taskfile-guide.md#database-migration-commands)
for standalone CLI installation and troubleshooting.

For v0.8, migration 000003 adds private saved views with owner cascade
deletion and per-resource name/default constraints. Run permission sync
after upgrading. Rolling back migration 000003 removes saved views only.
