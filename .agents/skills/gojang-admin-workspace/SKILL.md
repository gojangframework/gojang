---
name: gojang-admin-workspace
description: Work on Gojang's registry-driven admin panel. Use when customizing admin model overrides, fields, hooks, list columns, readonly or hidden fields, admin CRUD behavior, admin workspace templates, or permission-controlled admin routes under /admin.
---

# Gojang Admin Workspace

Use this skill for the permission-controlled admin panel and generic CRUD workspace.

## Workflow

1. Read `app/gojang/admin/README.md` and `docs/architecture-separation.md` before changing admin behavior.
2. Inspect current registry overrides in `app/gojang/admin/models.go`.
3. Remember that plain generated Ent models are discovered from `*models.Client`; add `RegisterModel` only for admin-specific overrides.
4. Prefer registry configuration over model-specific admin handlers:
   - `ListFields`
   - `HiddenFields`
   - `ReadonlyFields`
   - `OptionalFields`
   - `CustomFields`
   - `BeforeSave`, `BeforeCreate`, `BeforeUpdate`
   - `QueryModifier`
5. Change admin templates only for generic workspace behavior shared by resources.
6. Run focused admin tests first, then all tests:
   - `go test ./app/gojang/admin`
   - `go test ./...`

## Architecture Rules

- Keep admin and public site concerns separate.
- Admin routes are mounted under `/admin` and protected by authentication, workspace permission, and audit middleware.
- Canonical resource workspaces use `/admin/t/{resource}`.
- Public handlers must not branch on `/admin` paths or render admin templates.
- Admin renderer and templates live under `app/gojang/admin/`; public renderer and templates live under `app/gojang/views` and `app/views`.

## HTMX 4 workspace behavior

- Use separate request groups for grid navigation and drawer opening. Render a new drawer with `innerHTML` so it starts with that record's values.
- Morph the grid and cells using stable IDs. Return the grid and count as separate partials and dismiss the drawer only after a successful write.
- Preserve the latest grid selection if a filter or page changes during a drawer save. Review `gojang-htmx.js` before changing grid or drawer targets.
- Return HTTP 422 for validation and route other errors to `#request-errors`. Run `task test-ui` when changing these interactions.

## Registry Tips

- Do not add `RegisterModel` only to make a generated Ent model appear; `NewRegistry(client)` discovers Ent clients automatically.
- Add virtual admin-only inputs with `CustomFields` and clean them from the data map in hooks.
- Hash or validate sensitive values in `BeforeSave`, as the User registration does for password fields.
- Assign current-user-owned fields in `BeforeCreate` with `middleware.GetUser(ctx)`.
- Use `QueryModifier` to eager load relationships displayed in grid/list fields.
- Hide sensitive generated fields such as password hashes, email verification tokens, and password reset tokens.

## Useful References

- Admin package guide: `app/gojang/admin/README.md`
- Registry implementation: `app/gojang/admin/registry.go`
- Admin handlers: `app/gojang/admin/handler.go`
- Admin templates: `app/gojang/admin/views/`

## Authorization in 0.7

Filter request-local resource metadata with visibleResource. Check both ends of relations, drawer writes, inline edits, record counts and direct requests. Keep Role, Permission, UserRole and RolePermission internal. Only superusers manage assignments. See `docs/authorization.md`.


Access control uses the shared workspace sidebar, `access_queries.go` and
`views/access*.partial.html`. Preserve the full-page fallback and the
`access-list` HTMX partial, query filters and deep-linked drawers. Keep
permission filtering, bulk checkbox controls, and assignment previews
separate from authorization enforcement. Use the dedicated mutation handler
rather than generic CRUD.

## Workspace data management in 0.8

Read `docs/admin-workspace.md` before changing advanced filters, saved views,
bulk actions or CSV operations. Use the shared workspace criteria and
parameterized Ent predicates. Reject unsupported or ambiguous filters for
data-wide operations. Keep AdminSavedView internal and owner-scoped.
Configure allowlists through ModelRegistration.Operations and preserve
mutation hooks with the transaction-bound client. Never enable generic
User bulk mutations. Use explicit scoped permissions, single-use previews
and bounded operations. Run workspace-data browser and API tests.

Keep the data-management panels responsive and scoped to admin CSS. Reveal batch
actions only when records are selected or the all-matching scope is active;
keep the count, checkbox state and scope synchronized after grid swaps. Render
CSV previews as field-ordered tables. Preserve accessible labels, keyboard
dismissal and the native CSRF-protected form contracts.
