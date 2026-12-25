---
name: gojang-add-data-model
description: Add or modify data-backed features in a Gojang app. Use when creating Ent schemas, generated model code, CRUD handlers, forms, feature route packages, templates, migrations, or admin overrides for a resource.
---

# Gojang Add Data Model

Use this skill to add an application resource with database-backed behavior.

## Workflow

1. Read `docs/quick-start-data-model.md` for simple resources or `docs/creating-data-models.md` for relationships, validation, or production-ready flows.
2. Add or update the Ent schema in `app/schema/<resource>.go`.
3. Run `go generate ./app/gojang/models` after schema changes.
4. Add form structs and validation tags in `app/views/forms/forms.go` when the public UI accepts user input.
5. Create a feature package such as `app/products/` with:
   - `<resource>.handler.go`
   - `<resource>.route.go`
   - `templates/index.html`
   - `.partial.html` templates for modal/forms/list fragments as needed
6. Register the feature route in `app/cmd/web/main.go`.
7. Rely on admin auto-discovery for plain generated Ent models; add or update `app/gojang/admin/models.go` only when the resource needs admin overrides.
8. Run `go test ./...`; if generated code changes, also inspect generated files for expected field and edge names.

## Patterns

- Reuse typed form controls and the public dialog from [Public site components](../../../docs/public-components.md). Follow `app/posts/` for user-owned CRUD with HTMX 4 and authorization checks. Return a populated HTTP 422 form on validation failure. Use the [HTMX guide](../../../docs/htmx-patterns.md) for success responses that refresh a list and close the editor.
- Keep public feature handlers under the app feature package. Do not add model-specific admin handlers unless the generic admin registry cannot express the behavior.
- Use Ent predicate packages for queries, for example `post.IDEQ(id)`.
- Use generated field constants such as `post.FieldCreatedAt` where available.
- Protect create/update/delete routes with `middleware.RequireAuth(sm, client)`.
- Check ownership with `middleware.OwnsResource(r, ownerID)` for user-owned records.

## Auth Model Pattern

- Keep auth token fields on `app/schema/user.go`: `is_email_verified`, sensitive nullable `email_verification_token`, nullable `email_verification_expiry`, sensitive nullable `password_reset_token`, and nullable `password_reset_expiry`.
- Add unique indexes for token fields when adding auth-token columns so verification and reset lookup stays direct and unambiguous.
- Run `go generate ./app/gojang/models` after auth schema changes. If the app uses versioned SQL, add matching files in `app/gojang/models/migrations/sqlite/` and `app/gojang/models/migrations/postgres/` for the backends it supports.
- Test the SQL against the Ent schema and keep already-applied migrations stable.

## Admin Integration

- Plain generated Ent models are discovered from `*models.Client` after `go generate ./app/gojang/models`; no `RegisterModel` call is needed just to show the resource.
- Prefer `registry.RegisterModel(admin.ModelRegistration{...})` overrides in `app/gojang/admin/models.go` only for custom admin behavior.
- Use `BeforeCreate`, `BeforeUpdate`, or `BeforeSave` hooks for admin-only data transforms.
- Use `QueryModifier` for eager loading relationships that list fields display.

## Useful References

- Quick start: `docs/quick-start-data-model.md`
- Full guide: `docs/creating-data-models.md`
- Existing feature: `app/posts/`
- Admin model overrides: `app/gojang/admin/models.go`

## Authorization in 0.7

Inspect generated ResourceKeys and permission constants. Run permissions-check after migration and review new keys before permissions-sync. New resources receive no ordinary grants. Explicitly migrate renamed keys before retiring the old ones. See `docs/authorization.md`.

In 0.8, optionally configure ModelRegistration.Operations to allow specific
CSV and bulk capabilities. Generated resources get operation permission keys,
but configuration and explicit role grants are both required. Preserve hooks
and review `docs/admin-workspace.md`.
