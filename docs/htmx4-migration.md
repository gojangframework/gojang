# HTMX 4 migration

Gojang uses the core HTMX 4.0.2 distribution, served locally from
`/static/vendor/htmx/4.0.2/htmx.min.js`. The adjacent README records its source
and SHA-256 checksum; preserve the upstream license when upgrading.

Both layouts load the shared bootstrap once. It supplies CSRF headers through
`htmx:config:request` and `event.detail.ctx.request.headers`. Hidden form tokens
remain available for native submissions. reCAPTCHA resets on `htmx:finally:request`.
The CSP does not require unpkg or unsafe-eval.

Post mutations return `<hx-partial>` commands to morph the list and clear the
modal. Admin mutations morph the grid, update the toolbar count, and clear the
drawer from one query result. Cell updates use `outerMorph`; stable record and
field IDs preserve identity. Grid GETs replace stale requests; cell mutations
queue the latest edit rather than aborting a database write. Drawer saves use the
current grid query even when its filters or pagination changed after opening.
Grid refreshes update the toolbar count, and deleting the last row on a final
page returns to the remaining populated page.

Editor requests carry a client-side revision. Closing/opening an editor invalidates
older responses for that editor while preserving successful list/grid updates.
Use `gojangCloseEditor('modal')` or `gojangCloseEditor('record-drawer')` when closing
an editor so pending GETs cannot reopen it.

Validation uses HTTP 422 and retains non-sensitive submitted values. Other HTTP
errors, including CSRF 403 and rate-limit 429, swap escaped HTML into the persistent
`#request-errors` region. Transport failures display a retry message. Authentication
continues to use `HX-Redirect`. Only successful responses close editors.

Public page rendering honors `HX-Request-Type: full`; missing/partial retains
fragment behavior for HTMX requests. Explicit partial rendering always returns a
fragment. Responses vary on HX-Request and HX-Request-Type.

Defaults: same-origin Fetch, explicit inheritance, 60-second request timeout,
server-refetched history. Target current Chrome/Edge, Firefox, and Safari.

## Verification and release

Run `go test ./...` with CGO_ENABLED=1 and a C compiler for SQLite-backed tests,
then `task build`. Run `npm ci`, `npx playwright install`, and `npm run test:ui`
for Chromium, Firefox, and WebKit browser coverage.

Run the pinned read-only checker with `npx htmx.org@4.0.2 upgrade-check --
./app/views/templates ./app/posts/templates ./app/gojang/admin/views`.
Its line-based inheritance heuristics can flag nested requests that already have
explicit targets/swaps and the user-delete button's own CSRF header. Review those
warnings against the actual element; do not add inheritance indiscriminately.
It also flags the new `hx-disable` request-disabling attributes as legacy syntax;
these deliberately use the HTMX 4 meaning and must not become `hx-ignore`.

Deploy binary, templates, and assets together. Refresh existing pre-upgrade tabs.
Smoke-test post CRUD, admin edits, validation, redirects, and rate limiting in
staging. Monitor HTTP errors and browser errors. Roll back the entire release,
including response templates, if necessary. No database migration is required.
