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
