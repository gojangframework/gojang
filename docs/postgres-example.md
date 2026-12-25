# Deploy and upgrade the built-in Post model

For the current release follow the [0.7 migration and permission sync](authorization.md). The example below uses historical binaries.

For a v0.5.1 installation moving to v0.6.0, use the [PostgreSQL release workflow](./deployment-guide.md#postgresql-release-workflow) and keep the existing migration history. The walkthrough below records the earlier v0.5.0 to v0.5.1 upgrade.

This walkthrough uses the shipped [Post Ent schema](../app/schema/post.go).
The registry discovers it automatically. The model registration configures
the grid and supplies the signed-in staff member as the author when a record
is created. Use a disposable PostgreSQL database to try the full workflow.

## Start v0.5.0

Install a supported, patched Go toolchain and PostgreSQL. Use a database and
role you can discard. These shell commands assume PostgreSQL is running
locally and that your local database role can create an empty database.

~~~bash
createdb gojang_walkthrough
git clone --branch v0.5.0 https://github.com/gojangframework/gojang.git gojang-walkthrough
cd gojang-walkthrough

export DATABASE_URL='postgres://localhost:5432/gojang_walkthrough?sslmode=disable'
export AUTO_MIGRATE=false
export DEBUG=true
export DEVHOST=127.0.0.1
export PORT=8080
export APP_BASE_URL='http://127.0.0.1:8080'
export CGO_ENABLED=0

go run ./app/cmd/migrate up
go run ./app/cmd/seed
go run ./app/cmd/web
~~~

Use your local database credentials in the URL if PostgreSQL requires them.
The HTTP and SSL settings above are for the local walkthrough. The
[production environment example](deployment-guide.md#postgresql-release-workflow)
uses TLS and runs the migration job separately.

## Create and edit a record

1. Open http://127.0.0.1:8080/admin/t/post?view=grid and sign in with the
   seeded staff account.
2. Choose **Add record**, enter the subject `Walkthrough post` and a body, and
   save. The grid shows the current account as the author.
3. Open the record and change its body. Check that the new value appears in
   the grid after saving.
4. Visit http://127.0.0.1:8080/posts and confirm the post appears on the
   public list.

## Upgrade to v0.5.1

Stop the local web process. Keep the PostgreSQL URL and `AUTO_MIGRATE=false`
set in the same shell.

~~~bash
pg_dump -Fc "$DATABASE_URL" > gojang-walkthrough-before-upgrade.dump
git fetch origin tag v0.5.1
git switch --detach v0.5.1
go build -o ./gojang-migrate ./app/cmd/migrate
go build -o ./gojang-web ./app/cmd/web
./gojang-migrate up
./gojang-web
~~~

In production, run the migration binary as the release job before starting
new web instances. The v0.5.1 migration reports no pending changes on the
v0.5.0 schema. The web process checks the schema at startup.

Sign back in after restarting. Verify that the post, its edited body, and its
author survived. Open the grid's **Search** control and search for the subject. Edit the record once more, then delete it and
confirm it disappears from the public list.

CI rehearses the same migration with the v0.5.0 binary, an existing post and
author, and the current startup schema check.
[PostgreSQL migration tests](../app/cmd/migrate/main_test.go) ·
[GitHub Actions runs](https://github.com/gojangframework/gojang/actions/workflows/test.yml)
