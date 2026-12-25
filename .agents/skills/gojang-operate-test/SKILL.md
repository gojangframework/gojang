---
name: gojang-operate-test
description: Run, test, migrate, seed, build, or prepare deployment for a Gojang app. Use for Taskfile commands, Ent generation, database migrations, seed data, local development server workflow, structured logging checks, deployment readiness, and test strategy.
---

# Gojang Operate Test

Use this skill for operational workflows: local runs, tests, migrations, seeds, builds, and deployment checks.

## Core Commands

Prefer Taskfile commands when Task is available:

```bash
task dev
task build
task test
task test-ui
task schema-gen
task migrate
task migrate-down
task seed
```

Use Go 1.26 or newer. Task sets `CGO_ENABLED=0`. For plain Go commands, set it in the shell first (`export CGO_ENABLED=0` in Bash or `$env:CGO_ENABLED = '0'` in PowerShell):

```bash
go run ./app/cmd/web
go build -o bin/web ./app/cmd/web
go test ./...
go generate ./app/gojang/models
go run ./app/cmd/migrate up
go run ./app/cmd/seed/main.go
```

## Workflow

1. Read `Taskfile.yml` before assuming command names.
2. Read `docs/taskfile-guide.md` for migration workflows.
3. Read `docs/testing-best-practices.md` before adding or reshaping tests.
4. Read `docs/deployment-guide.md` or `docs/distributed-deployment.md` for production deployment work.
5. Read `docs/logging-guide.md` before changing logging behavior.
6. Run the narrowest useful test first, then `go test ./...` before finishing code changes.
7. For HTMX changes, use `npm ci`, `npx playwright install`, and `task test-ui`.
   The browser fixture uses in-memory SQLite and stubbed email and reCAPTCHA.
   Use `docs/htmx4-migration.md` for rollout and smoke test steps. For public component changes, verify the embedded assets and rerender the gallery snapshot when the docs checkout is part of the task.

## Migration And Generation Rules

- Run `go generate ./app/gojang/models` after Ent schema changes.
- Use `task migrate-create name=<snake_case_name>` for SQLite and add `dialect=postgres` for PostgreSQL. Each dialect has an embedded SQL migration directory.
- Start with a new database and choose either Ent startup migration (the default) or versioned SQL. For versioned SQL, set `AUTO_MIGRATE=false` and apply `task migrate` and `task permissions-sync` before running web or seed.
- Ordinary builds and tests use pure Go SQLite. The separate race suite uses `CGO_ENABLED=1` and a C compiler.
- Do not delete or rewrite existing migrations unless the user explicitly asks and the change is safe for the current project state.

## Environment Checks

- Local config comes from `.env`; example defaults live in `.env.example`.
- Server address is built from `DEVHOST` and `PORT`.
- Use `DATABASE_URL=sqlite://./dev.db` for the pure Go SQLite driver, or a `postgres://` URL for PostgreSQL.
- Auth email links use `APP_BASE_URL`.
- Email delivery uses SES first when `AWS_SES_ACCESS_KEY_ID`, `AWS_SES_SECRET_ACCESS_KEY`, `AWS_SES_REGION`, and `AWS_SES_FROM_EMAIL_ADDRESS` are configured.
- SMTP remains the fallback when SES is incomplete and `SMTP_HOST` is configured.
- The email service is disabled only when neither SES nor SMTP is configured.

## Auth Email Test Checklist

- Cover registration auto-sending verification, unverified login redirecting without resend, resend token reuse, expired-link resend, successful verification token clearing, and protected route redirects for unverified users.
- Cover forgot-password generic success for unknown email, active-user reset email, invalid or expired reset pages, successful reset clearing tokens and verifying email, and reset token reuse failure.
- Cover SES message construction, SMTP fallback, provider precedence, full queue behavior, shutdown behavior, and password-reset email content.
- Run `go test ./app/gojang/http/handlers`, `go test ./app/gojang/http/middleware`, `go test ./app/gojang/utils`, and `go test ./...` after auth email changes.

## Useful References

- Task guide: `docs/taskfile-guide.md`
- Testing guide: `docs/testing-best-practices.md`
- Deployment guide: `docs/deployment-guide.md`
- Distributed deployment: `docs/distributed-deployment.md`
- Logging guide: `docs/logging-guide.md`

## Authorization in 0.7

For versioned deployments run task migrate, review task permissions-check, then run task permissions-sync once and recheck before startup. Verify a known superuser and review the legacy staff backfill. Run tests/ui/rbac.spec.mjs with two sessions. See `docs/authorization.md`.

For 0.8, apply migration 000003 for private saved views and sync the operation
permissions. Run the workspace data API and browser tests, verify rollback
on disposable databases, and retain instance routing for previews in
multi-instance deployments. See `docs/admin-workspace.md`.
