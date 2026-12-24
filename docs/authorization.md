# Role-based authorization in Gojang 0.7

A verified, active user receives the union of the permissions on their unexpired
role assignments. A missing principal, an unknown permission, or a missing grant
denies access. A superuser has every registered permission, subject to account
and last-active-superuser protections. Authentication and public routes remain
separate. Anyone can still read the public post list.

## Configure a role

1. Sign in as a verified superuser. Open **Admin → Access control** at
   `/admin/access`. System roles are read-only. Only superusers can change roles,
   assign them, revoke them or save the shared workspace order.
2. Create **Post reviewer** with `admin.access` and `posts.view`. Leave
   `users.view` unchecked to keep user records and author relations out of the grid.
3. Under **User access**, select an account, review effective permissions and
   assign the role. An optional expiration date takes effect at 00:00 UTC.
4. For strictly read-only access, revoke **Member** and any other role that
   grants writes. Adding a narrower role never subtracts permissions. Test in
   another session at `/admin/t/post?view=grid`.
5. To retire a custom role, revoke its assignments, including expired entries,
   then delete it. Successful changes emit structured `access.changed` logs.
   Retain these logs externally if you need a durable history.

| Grant | Effect |
| --- | --- |
| `admin.access` | Enter the workspace. No records are visible by this grant alone. |
| `<resource>.view` | Open a model's grid and drawers. Related links require access to the target too. |
| `<resource>.create`, `.update`, `.delete` | Corresponding write operation. Admin writes also require view access. |
| `posts.update_own`, `posts.delete_own` | Owner-only actions in the public posts feature. No generic grid write access. |
| `users.view` | Access the separate /users directory. The corresponding write grants control mutations. |

Treat user administration as privileged. It includes editing credentials for
ordinary accounts. Only superusers can modify superuser accounts, grant superuser
status or change another user's account with a non-Member role. Roles and
assignments have dedicated controls and are excluded from generic CRUD.

## Upgrade from 0.6.2

Back up and restore a rehearsal copy. Verify that a known active, verified
superuser can sign in. Use the seed command for initial setup if needed.
Pause account writes during the transition. Review all staff accounts and
application-specific uses of `IsStaff`, `RequireStaff` and `OwnsResource`.

For versioned SQLite and PostgreSQL installations, keep your migration history.
If your app already uses migration 2, allocate the next available version to the
new SQL pair before applying it. Build all commands from the same checkout.

```sh
task migrate
task permissions-check
# Review pending keys and user IDs. Exit 1 means changes are pending or an error occurred.
task permissions-sync
task permissions-check
task run
```

The check performs a transactional preview and rolls it back. Review errors
before syncing. Run sync once per release against the web database. With
`AUTO_MIGRATE=false`, web startup refuses pending changes. With Ent automatic
migration, startup creates the schema and synchronizes the catalog; start a
single instance first. Never apply the SQL baseline over an Ent-created database.

- First sync assigns **Member** to existing ordinary accounts and **Legacy staff**
  to existing staff, skipping superusers. Inactive and unverified users cannot
  exercise grants. Member grants creation and own-post changes. Legacy staff
  grants workspace access and CRUD on posts and users. Review custom resources
  separately. The legacy staff flag has no ongoing authorization effect.
- Registration and the built-in account editors assign Member on account creation.
  For custom provisioning use `authz.AssignMember(ctx, tx.Client(), id)` in the
  same transaction, or explicitly provision another role.
- Subsequent syncs preserve revocations. New models receive no ordinary grants.
  Removing a key disables it and removes its grants. Migrate renamed keys explicitly
  before sync if assignments should survive. Review grants before restoring a key.
- Check public post ownership, role assignments, both user editors and direct
  grid access before restarting traffic. Avoid running old and new versions
  together. Old binaries still trust staff flags. Rolling migration 2 down
  destroys role data. Restore the matched application and database backup for recovery.

## Add permissions to a feature

Run `task schema-gen` after editing Ent schemas, then inspect
`app/gojang/models/permission_metadata.go`. The generator derives plural snake-case
namespaces from Go model names. The admin registry uses the same map. For
custom actions, import `github.com/gojangframework/gojang/app/gojang/authz`
in `app/access/permissions.go` and add this call inside `Register`:

```go
authz.Register("reports.export", "Export department reports")
```

The web and permission commands call this once at startup. Other entry points
must do the same before serving requests. Keys must match
`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`. Duplicate or invalid keys fail startup.
Run `task permissions-list`, check, sync and assign the new grant.

```go
r.Group(func(r chi.Router) {
    r.Use(middleware.RequireAuth(sm, client))
    r.With(middleware.RequirePermission("reports.export")).Post("/reports/export", export)
})
```

Use `authz.Can(ctx, models.PostUpdatePermission)`, `CanAny` or `CanAll` in Go.
Public templates can use `{{if can .Auth "reports.export"}}…{{end}}`.
These checks read a request snapshot, refreshed on the next request. The user
mutation service also reloads the actor and grants inside a serializable transaction.

Custom handlers must enforce their own record rules. Follow the post example
for separate edit/delete checks and conditional Ent writes. Apply visibility
predicates before count, search, sort and pagination. Generic admin grants cover
the entire model. Direct Ent calls, raw SQL and custom handlers are not automatically
filtered. Do not use these roles alone for tenant isolation.

## Verify

Run `go test -race ./...`, then `npm ci` and `task test-ui` with Playwright
browsers installed. Set `GOJANG_TEST_POSTGRES_URL` to a disposable database for
the PostgreSQL tests. Set `GOJANG_TEST_PREVIOUS_MIGRATE` to the previous migration
binary for the upgrade rehearsal. See `app/cmd/web/rbac_test.go` and
`tests/ui/rbac.spec.mjs` for direct request and two-session tests.
