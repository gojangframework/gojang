# Admin workspace data management (v0.8)

Open a resource under `/admin/t/{resource}?view=grid`. Gojang discovers Ent
resources and provides generic CRUD, search, filters, columns, sorting,
pagination and the record editor. Version 0.8 adds private saved views and
optional data management actions.

## Advanced filters

Open **Advanced filters**, choose **All conditions** (AND) or **Any condition**
(OR), add up to 20 conditions, and apply. Search and the existing single filter
are combined with the advanced group using AND. Changes reset pagination.
Filtering is performed in SQL before the count and page query, including in
related grids. Text comparisons are case-insensitive and treat wildcard
characters literally. Empty means NULL or an empty string for text fields.
Negative comparisons follow SQL NULL semantics.

| Field | Supported advanced operators |
| --- | --- |
| Text and email | Equals, not equals, contains, does not contain, starts with, ends with, one of, empty |
| Integer and float | Equals, not equals, comparisons, between, one of, empty |
| Boolean | Equals, not equals, one of (true/false), empty |
| Date and time | Equals, comparisons, between, on date, one of, empty |
| UUID ID | Equals, not equals, one of, empty |

Enter a range as `lower..upper`, a list as comma-separated values, and dates as
`YYYY-MM-DD` or RFC3339 timestamps. "On date" uses a UTC calendar day. Other
date comparisons use UTC midnight for a date without a time.

Advanced filters use repeated `adv_field`, `adv_op`, and `adv_value`
parameters and `adv_logic=and|or`. The old `filter_field`, `filter_op`,
and `filter_value` parameters still work. Only authorized, visible, real Ent
scalar fields are accepted. Invalid advanced filters fail closed. The legacy
formatted-value filter and sort can fall back to in-memory processing for the
grid. Bulk matching and export reject such unbounded filtering.

## Saved views

Choose **Saved views**, enter a name and save the current grid. A view stores
search, filter, sort, selected columns, column order and page size. It starts on page one.
Load, rename, duplicate, update, delete or set a view as the default for the
resource. The default applies when opening the resource without an explicit
query. Reset grid bypasses the default. Private views never grant additional
resource or field access. Saved views are versioned; unavailable criteria
must be corrected before reuse. Related record contexts cannot be saved.
There are at most 50 saved views per user and resource; each name is unique.

## Bulk actions

Select individual records or the page checkbox to reveal the action toolbar.
Selected rows are highlighted. The Records scope menu also supports all matching
records (up to 500) without selecting individual rows. Choose an action and
review the target count and details, then confirm. Clear selection resets the
scope to selected records. Deletion has a distinct destructive confirmation. All-matching actions snapshot the exact IDs
and reject execution if membership changes. Explicitly selected records
are reloaded inside the authorized scope before execution.

The built-in actions are update an eligible field and delete. Developers
can register custom actions for their business logic. The operation is
transactional; a failure rolls back every database write. Confirmation
tokens are single-use, bound to the user and resource, and expire after 10
minutes. Preview state is held in server memory. In multi-instance deployments,
route the confirmation to the same instance (sticky session) or retry the
preview if it expires or the instance restarts.

User account bulk mutation is intentionally unavailable. Account changes
must use the existing protected user-management service.

## CSV export

Choose **Export CSV**, all matching records or the current page, authorized
columns, field names or labels, and optionally a UTF-8 BOM for Excel.
The bulk toolbar can also export selected records. Export streams database
pages in a serializable transaction with deterministic ordering. Date/time
values use UTC RFC3339. Spreadsheet formula-like text values are prefixed
with an apostrophe. Export is capped at 100,000 rows and uses batches of 500.

## CSV import

Choose **Import CSV** and download a template. Upload a UTF-8 CSV with
headers matching field names or display labels, or enter explicit header
mappings. Unmapped columns are ignored. Required fields must be mapped.
Optional blank values leave Ent defaults in effect. Preview displays a table of the first five mapped records in resource field
order and validates types, required fields and any configured preview validator. Download the error
report if necessary. Confirmation creates records with the same
`BeforeSave` and `BeforeCreate` hooks as the drawer. Ent constraints and
mutation hooks are checked during execution. A failed transaction creates
no records. Version 0.8 supports creation only (no upsert or relationship
mapping). The maximum upload/request size is 10 MiB and the maximum row
count is 1,000.

The data management panels adapt to narrow viewports and can be dismissed
by clicking outside or pressing Escape while focus is inside the panel.

## Developer configuration

Data movement and bulk mutation are opt-in. The included Post registration
demonstrates all built-ins. Use Go field names in allowlists, and keep
sensitive, hidden, relation, virtual and protected fields excluded.

```go
registry.RegisterModel(admin.ModelRegistration{
    ModelType: &models.Post{},
    SearchFields: []string{"Subject", "Body"},
    Operations: admin.WorkspaceOperations{
        ExportFields:       []string{"ID", "Subject", "Body", "CreatedAt"},
        ImportFields:       []string{"Subject", "Body"},
        BulkEditableFields: []string{"Subject", "Body"},
        BulkDelete: true,
        ValidateImport: func(ctx context.Context, row map[string]interface{}) error {
            // Pure preview validation (do not mutate the database).
            return nil
        },
    },
    // Preserve the app's existing hooks and query modifier here.
})
```

The example is an extension to model registration. Keep the existing Post
author assignment hook when overriding the included Post model. Set opt-in
capabilities only when hooks are transaction-safe. For custom operations use
`WorkspaceOperations.Actions` and register the custom permission in the
shared application permission startup code. Custom callbacks receive a
transaction-bound Ent client and already authorized record IDs. Enforce
application-specific policies within the callback. Avoid external side
effects inside a transaction, which cannot roll them back.

```go
admin.BulkAction{
    Name: "archive",
    Label: "Archive selected",
    Permission: "products.archive",
    Execute: func(ctx context.Context, client *models.Client, ids []uuid.UUID) error {
        // Use the supplied transactional client and implement application policy.
        return nil
    },
}
```

Generated resources include `export`, `import`, `bulk_update` and
`bulk_delete` permission keys. Every action requires `admin.access` and
the resource's `view` grant. Import also requires `create`; bulk update
requires `update`; bulk deletion requires `delete`. Existing roles do not
automatically acquire these new permissions. Custom actions require their
registered permission and must enforce business-specific write rules.
Use the access editor to assign the new grants explicitly.

## Upgrade and verify

Back up the database. Versioned deployments run `task migrate` (migration
000003), `task permissions-check`, `task permissions-sync` and another
check before starting the web server. Automatic migration creates the
internal saved-view table and synchronizes permissions at startup. Rolling
back migration 000003 removes stored views. Confirm a known superuser can
load the grid and existing roles have only the intended permissions.

Run `go test ./...`, `go test -race ./...`, and `task test-ui`. See
[authorization](authorization.md), [deployment](deployment-guide.md), and
[the admin package guide](../app/gojang/admin/README.md).
