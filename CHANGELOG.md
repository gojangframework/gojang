## v0.8.0 (2026-12-25)

- Add typed, database-backed advanced filters with AND/OR conditions and preserve grid state across HTMX interactions.
- Store private saved views, default preferences and versioned configuration in Ent, with SQLite and PostgreSQL migrations.
- Add explicit and all-matching record selection, transactional bulk update/delete, custom action registration and single-use confirmations.
- Add permission-controlled streaming CSV export and create-only CSV import with templates, mapping, validation, preview and error reports.
- Refine workspace data controls with contextual selection actions, responsive filter and CSV panels, saved-view cards, and tabular operation previews.
- Preserve model hooks and query modifiers. Add operation-specific grants, audit summaries, migration tests, server integration tests and browser coverage.

### Upgrading from v0.7.0

Back up your database. For versioned SQL deployments, apply migration 000003
with `task migrate`, then run `task permissions-check`, `task permissions-sync`
and check again before starting web. Existing role assignments are unchanged.
Explicitly grant export, import and bulk permissions to the intended roles.
Automatic migration creates the saved-view table and synchronizes permissions.
See the [admin workspace guide](docs/admin-workspace.md). Rollback drops saved views.

## v0.7.0 (2026-12-24)

- Add database-backed roles, multiple assignments, optional UTC expiration, request-scoped grants, generated Ent CRUD keys and custom actions.
- Add superuser access controls at `/admin/access` for role editing, assignment, revocation and effective permission review. Keep authorization tables outside generic CRUD.
- Integrate Access control into the admin workspace with paginated role and user tables, a searchable permission matrix, role duplication, assignment previews, expiration indicators and effective grant sources. Keep the existing database schema.
- Enforce model and write permissions across admin grids, drawers, inline edits, related resources and both account editors. Keep post lists public and enforce author-only grants in the public editor.
- Add permission commands, transactional account safeguards, SQLite and PostgreSQL migrations, browser coverage and an authorization skill.

### Upgrading from v0.6.2

**Access behavior changes.** Confirm a verified superuser, back up the database
and review the [upgrade guide](docs/authorization.md). With versioned SQL, run
`task migrate`, preview `task permissions-check`, then apply `task permissions-sync`
and check again before starting the web server. Automatic migration synchronizes
at startup. Initial sync maps ordinary users to Member and staff to Legacy staff.
Explicitly assign custom model grants. Replace checks of `IsStaff` in application
code. Rolling back the new SQL migration drops role data.

## v0.6.2 (2026-12-24)

- Restrict superuser status changes and edits or deletions of superuser accounts to superusers in `/users` and `/admin`, including inline grid edits.
- Prevent demotion, deactivation, or deletion of the last active superuser, including during concurrent requests. Add regression coverage for both user editors and concurrent deletions on SQLite and PostgreSQL.

### Upgrading from v0.6.1

Deploy the updated binary with your existing database schema.

## v0.6.1 (2026-12-24)

- Add nine form components for search and data entry: Combobox, Date Picker, Search Input, File Dropzone, Range Slider, Input Group, Tag Input, Rating, and OTP Input.
- Add Empty State, Stats, Description List, Timeline, and Carousel for displaying data and content.
- Add Popover, Button Group, Copy Button, and Command Palette for actions and navigation.
- Add reference documentation, gallery examples, and browser coverage for keyboard interaction, native form values, and HTMX fragment replacement.

### Upgrading from v0.6.0

Deploy the updated binary and its matching templates and component assets together. The HTMX version and database migrations are unchanged.

## v0.6.0 (2026-12-06)

- Add reusable public UI components for form controls, navigation, content, dialogs, and request feedback. Components use named Go templates, typed view data, plain CSS, and small browser scripts. See the [public component reference](docs/public-components.md).
- Bundle public component CSS and JavaScript from embedded assets. Support feature-owned templates in `app/<feature>/templates/components/` and keep the existing `table` template and renderer table data types compatible.
- Use shared form controls and a native dialog for public post creation, editing, and deletion. Preserve submitted values on HTTP 422 and keep stale editor responses from replacing a newer editor.
- Update sign-in to support both native and HTMX submission. Preserve email and the requested destination on validation failure.
- Add an interactive component showcase and an Airtable-style admin workspace preview to the app homepage.
- Add renderer and browser coverage for public components. Update the docs and AI skills, and add a command that exports the rendered examples for the [documentation gallery](https://gojangframework.github.io/components/).

### Upgrading from v0.5.1

Deploy the binary and its matching public templates together. If you maintain a
custom public layout, load `/static/components.css` and `/static/components.js`
alongside the existing HTMX scripts before adopting the components. Continue
with the existing database migration history. The bundled HTMX version remains
4.0.2.

## v0.5.1 (2026-12-05)

- Fix `task migrate` and `task migrate-down` so they run the full migration command. Verify that a fresh PostgreSQL database can migrate and seed a UUID-backed superuser. [#12](https://github.com/gojangframework/gojang/issues/12)
- Apply supported admin filters and sorts in the database before pagination. Enable record search on configured text fields, including user email and post subject and body. Admin queries honor Ent storage keys, explicit grid sorts, and Unicode text matching on SQLite and UTF-8 or LATIN1 PostgreSQL.
- Run HTMX tests in Chromium, Firefox, and WebKit in CI. Add route tests for staff access and post ownership, and verify that a PostgreSQL database upgraded from v0.5.0 retains its existing records.
- Run `govulncheck` on the latest Go 1.26 patch and fail CI when it reports reachable vulnerabilities.
- Document the PostgreSQL release workflow and add a [worked upgrade example](docs/postgres-example.md).

When upgrading from v0.5.0, reuse the existing migration history. This release
bundles HTMX 4.0.2.

## v0.5.0

- Bundle HTMX 4.0.2 in the public and admin layouts and serve it from embedded assets. Both layouts use the same CSRF request handler. [#39](https://github.com/gojangframework/gojang/pull/39)
- Refresh the post list and admin grid with HTMX partials and morphing. Post and admin validation return HTTP 422 and preserve submitted values. CSRF and rate-limit errors appear in a shared alert without replacing the editor.
- Keep the current editor and grid selection when earlier requests finish late. Drawer saves refresh the latest grid selection, and deleting the last row on a page returns to a populated page.
- Add a Playwright suite for Chromium, Firefox, and WebKit. See the [HTMX 4 migration guide](docs/htmx4-migration.md) for rollout and extension compatibility.
- Add an explicit [upgrade path for the bundled legacy SQLite migrations](app/cmd/migrate/README.md#upgrade-a-database-created-by-the-legacy-sqlite-migrations).
- Translate the landing page's AI Skills section in all supported languages and display the current year in the public footer.

v0.4.0 - 12/5/2026
- Build, run, test, migrate, and seed Gojang without a C compiler using `modernc.org/sqlite` v1.64.0. Requires Go 1.26.0 or newer. [#38](https://github.com/gojangframework/gojang/pull/38)
- Bootstrap fresh SQLite and PostgreSQL databases through Ent or matching versioned SQL migrations. With `AUTO_MIGRATE=false`, the web server checks the schema at startup. The migration command reports dirty rollbacks and rejects incomplete migration pairs.
- Keep post validation errors and submitted values in the modal. Successful post changes close the modal under the existing Content Security Policy.
- Run compiler-free builds and tests in CI on Linux, Windows, and macOS. Keep race testing in its own job.
- Upgrade Chi to v5.5.0, nosurf to v1.2.0, and `golang.org/x/net` to v0.62.0. [#36](https://github.com/gojangframework/gojang/pull/36)

v0.3.3 - 11/1/2026
- Bump golang.org/x/crypto from 0.42.0 to 0.52.0

v0.3.2 - 6/29/2026
- Google Analytics and reCAPTCHA integration
- Bug fix: admin site workspace showing related records correctly

v0.3.1 - 6/26/2026
- Email verification for new registration
- Forgot / reset password process implemented with email verifcation
- AWS SES email implementation 

v0.3 - 6/22/2026
- New file structure - app base folder - app dev files and gojang framework files separated
- New Airtable like admin site - all data model automatically ported - no more manual data model registry for admin site
- Docs updated to match the new file structure
- Gojang skills added - AI native framework - Gojang as a starting template for AI agents - start with comprehensive and secure boilerplate and save time and tokens
- addPage and addModel automations removed
- Ent schema files moved to more easily accessible location (app/schema)

v0.2 - 6/16/2026
- include view templates in builds
- email queueing
- Add upload hardening helpers
- csp-options
- rendering primitives

v0.1.4 - 10/26/2025
- UUID is used for data schema id
- bug fix: /users limited to privileged users

v0.1.3 - 10/21/2025
- admin panel update: data list pagination
- admin panel update: user management improvement

v0.1.1 - 10/18/2025
- Password complexity requirement improved
- Auth rate limiter enhanced
- New docs created

v0.1.0 - 10/15/2025
- Moved to new public repo from private dev repo
- Initial public release
