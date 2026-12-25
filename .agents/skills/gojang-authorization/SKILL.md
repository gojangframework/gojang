---
name: gojang-authorization
description: Add or review Gojang RBAC, role grants, permission synchronization, resource policies, ownership checks and authorization tests.
---

# Gojang authorization

1. Read `docs/authorization.md` and inspect `app/gojang/authz` and `app/access/permissions.go`.
2. Identify the resource, action and record boundary. Use generated keys where possible. Register application actions once in the shared startup function. Never use the legacy staff flag as an ongoing grant.
3. Protect routes with RequireAuth and RequirePermission. For ownership, check the actor and enforce the predicate on writes. Filter queries before counting or paginating. Keep sensitive account writes transactional.
4. Enforce admin.access, resource.view and the requested mutation separately. Check relation targets, sidebars, grids, direct URLs, drawers and inline edits. Never mutate shared registry metadata or expose role tables through generic CRUD.
5. Run task schema-gen after schema edits. Review paired migrations, permissions-check and the backfill on disposable SQLite and PostgreSQL databases. Keep actual assignments explicit.
6. Extend app/cmd/web/rbac_test.go and tests/ui/rbac.spec.mjs. Test missing grants, union, revocation without sign-out, blocked writes and protected accounts. Run go test -race ./... and task test-ui.


For access management UI changes, retain the shared sidebar, superuser-only
`/admin/access` route, bounded Ent list queries, and serializable mutations.
The matrix is built from registered model and custom permissions; filtering
must preserve hidden checked grants. Preview assignments without mutating
data, show active grant sources and mark expired assignments separately.
Run the access workspace and two-session browser tests.

In 0.8, generated resource permissions also cover export, import, bulk_update
and bulk_delete. Check these separately from ordinary CRUD; never implicitly
add them to existing roles. Enforce view and ownership for saved views,
keep AdminSavedView internal, and re-resolve batch grants inside the transaction.
See `docs/admin-workspace.md`.
