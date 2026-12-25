# HTMX Integration Guide

See the [Public site components](./public-components.md) reference for named templates and worked form, pagination, and dialog examples.

Gojang bundles **HTMX 4.0.2** and uses Go templates for pages and fragments.
See [migration and verification](htmx4-migration.md) for defaults, browser tests,
upstream checksums, and release instructions.

## Setup and CSRF

Both layouts load these embedded assets once:

```html
<script src="/static/vendor/htmx/4.0.2/htmx.min.js"></script>
<script src="/static/js/gojang-htmx.js"></script>
<meta name="csrf-token" content="{{.CSRFToken}}">
```

The shared bootstrap configures requests before Fetch encodes the body:

```javascript
document.addEventListener('htmx:config:request', event => {
    const token = document.querySelector('meta[name="csrf-token"]');
    if (token) event.detail.ctx.request.headers['X-CSRF-Token'] = token.content;
});
```

Keep hidden `csrf_token` inputs on forms for native submission. The header also
protects DELETE and PATCH requests. Never place CSRF tokens in URL parameters.

## Pages and fragments

Use `Renderer.Render` for request-aware pages. Normal navigation and
`HX-Request-Type: full` receive the layout. Other HTMX page requests receive the
content block. Page responses vary on HX-Request and HX-Request-Type.

Use `Renderer.RenderPartial` for endpoints that always return a fragment, and
`Renderer.RenderComponent` for reusable named components. Partials use the
`.partial.html` suffix. Business logic belongs in handlers and view models.

Public templates remain separate from generic admin workspace templates.
Canonical admin resource routes are `/admin/t/{resource}`.

## Opening an editor

Render `gojang/modal` with a `components.ModalData` value whose `ContentID` matches the opener’s target. For the built-in posts routes, use `ID: "posts-dialog"`, `Title: "Posts"`, `ContentID: "modal"`, and `ManagedEditor: true` in `.Data.Editor`.

```html
<button type="button" hx-get="/posts/new" hx-target="#modal" hx-swap="innerHTML"
        hx-sync="#modal:replace">
    New post
</button>
{{template "gojang/modal" .Data.Editor}}
```

The fragment supplies the editor heading and the form. The posts handler reroutes a validation error to the dialog body.

```html
<form hx-post="/posts" hx-target="#posts-list" hx-swap="none"
      hx-sync="this:drop" hx-disable="find button[type=submit]">
    <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">
    <input name="subject" required maxlength="255">
    <textarea name="body" required></textarea>
    <button type="submit">Create</button>
</form>
```

Use `hx-put` for edits, `hx-patch` for inline cell updates, and `hx-delete` for
deletes. DELETE includes an element's own data or explicitly included inputs,
not its enclosing form automatically. Add `hx-include="closest form"` only when
that form data is needed. ID-based deletes already receive the CSRF header.

## Multi-target success responses

After saving and loading the refreshed data successfully, return one response:

```html
<hx-partial hx-target="#posts-list" hx-swap="innerMorph">
    <!-- Render the complete current list, including its empty state. -->
</hx-partial>
<hx-partial hx-target="#modal" hx-swap="innerHTML"></hx-partial>
```

The list and modal targets stay mounted. The response refreshes the list and
clears the editor. The admin mutation envelope similarly updates the grid,
record count, and drawer. Do not close editors in an after-request callback:
validation and rendering failures must leave them usable.

Buffer the response with `htmxresponse.Render` before committing it. The concrete
post implementation is `PostHandler.renderUpdatedList`; generic admin mutations
use the mutation partial. A template or reload error must not send half of a
success envelope. Do not automatically retry failed writes: a database mutation
may already have completed before its refresh failed.

## Validation and failures

Return HTTP **422** for recoverable post/admin field-validation errors. Include
the populated form or cell and its errors. Use `HX-Retarget` and `HX-Reswap` to
send validation back to its editor when the normal success target differs.
Preserve non-sensitive input; never repopulate password fields.

HTMX 4 swaps HTTP error responses by default. Shared error responses use escaped
HTML and target the persistent `#request-errors` region instead of replacing a
form or grid. `htmxresponse.Error` sets the content type and retargeting headers
before committing the HTTP status. CSRF rejection uses 403; rate limiting uses
429 and retains Retry-After. Authentication redirects use the existing
`HX-Redirect` behavior.

Transport errors display a retry message through the shared bootstrap.
reCAPTCHA forms reset pending state on `htmx:finally:request`, including failed
requests. Browser validation remains native.

## Morphing and identity

`innerMorph` updates children; `outerMorph` updates the target itself and its
children. Both are in core and need no extension. Use stable IDs based on record
and field identity, especially for grid rows, cells, and inputs. Morphing can
preserve focus and selection while applying fresh server state. Ordinary
`innerHTML` remains appropriate when opening or clearing an editor.

## Explicit inheritance

Attributes do not implicitly inherit in HTMX 4. Mark only intended defaults:

```html
<section hx-confirm:inherited="Continue?">
    <button hx-delete="/items/123" hx-target="#items">Delete</button>
</section>
```

A request's own target, swap, or confirmation does not need `:inherited`.
`hx-disable` now disables controls during a request; `hx-ignore` skips processing.

## Request concurrency

Grid GETs share `hx-sync="#workspace-grid:replace"` so a stale response cannot
overwrite newer filters. Drawer GETs use their own
`hx-sync="#record-drawer:replace"` group and replace the editor with `innerHTML`.
Opening a drawer must neither cancel grid updates nor preserve another record's
unsaved form values. Close public dialogs with `data-gojang-close`. Managed editors use `gojangCloseEditor(id)` to invalidate pending responses. Stale editor responses may update their associated list or
grid but cannot replace or close the current editor. Drawer mutations use the
current grid query. If the selection changes during a write, the client fetches
fresh results for the latest filters or pagination and updates the toolbar count.
Inline cell mutations use `hx-sync="this:queue last"`
to serialize writes without aborting a database operation. Editor forms use
`drop` plus request-time button disabling to prevent duplicate submissions.

## Events and response headers

Use colon-separated lifecycle names: `htmx:config:request`,
`htmx:before:request`, `htmx:after:request`, `htmx:after:swap`, and
`htmx:finally:request`. Request and response details live under `event.detail.ctx`.
Fetch responses replace the old XHR object.

Custom notifications can still use HX-Trigger, which fires after swaps. Register
an explicit listener for your custom event. Gojang editor closing uses partial
responses rather than an implicit closeModal listener.

## Verification

Run Go tests with `CGO_ENABLED=0` and `task build`; SQLite uses pure Go. Install
browser test dependencies with `npm ci` and `npx playwright install`, then run
`task test-ui` or `npm run test:ui`. The tagged browser fixture uses an isolated
in-memory database and stubbed email/reCAPTCHA services.

The suite covers local assets, CRUD, 422 validation, error display, CSRF,
authentication redirects, morph identity, counts, request concurrency, duplicate
submission prevention, and reCAPTCHA recovery across Chromium, Firefox, and
WebKit. See the migration guide for the pinned upstream checker and its known
heuristic false positives.

## Admin workspace data operations

Keep the advanced filter state in every grid link/form including drawer
writes. Grid controls use HTMX partials; saved view mutations, operation
confirmations, uploads and downloads use native forms with CSRF tokens.
Selection controls reset on grid navigation. See [admin workspace](admin-workspace.md).
