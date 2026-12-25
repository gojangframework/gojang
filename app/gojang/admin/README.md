# Admin Package

Self-contained admin panel for Gojang framework.

## Structure

```
app/gojang/admin/
├── admin_renderer.go      # Admin template renderer (independent from public site)
├── admin_routes.go        # Admin route definitions
├── handler.go             # Admin workspace and CRUD HTTP handlers
├── models.go              # Model-specific admin overrides
├── registry.go            # Ent model discovery and reflection-based field metadata
└── views/
    ├── admin_base.html           # Admin base layout
    ├── admin_main.html           # Empty workspace fallback
    ├── workspace.html            # Airtable-style resource workspace
    ├── workspace_grid.partial.html
    ├── grid_cell.partial.html
    └── record_drawer.partial.html
```

## Key Features

- **Separate from public site**: Independent templates, renderer, and routes
- **Generic CRUD**: Automatic admin interface for discovered Ent models
- **Reflection-based**: Auto-discovers model fields and types
- **Smart field detection**: Automatically detects email, password, text, bool, int, time fields
- **HTMX 4**: Inline grid edits and drawer saves without page reloads
- **Type-safe**: Uses Ent's generated code for database operations

## Usage

### 1. Configure Overrides

Models are discovered from `*models.Client`. Use `models.go` only for admin-specific overrides:

```go
func RegisterModels(registry *Registry) {
    // Optional: override fields, hooks, icons, or list columns.
}
```

### 2. Mount Admin Routes

In `main.go`:

```go
// Setup admin
adminRenderer, _ := admin.NewAdminRenderer(cfg.Debug)
adminRegistry := admin.NewRegistry(client)
admin.RegisterModels(adminRegistry)
adminHandler := admin.NewHandler(adminRegistry, adminRenderer, client)

// Mount admin routes
r.Mount("/admin", admin.AdminRoutes(adminHandler, sessionManager, client))
```

### 3. Access Admin Panel

Navigate to `http://localhost:8080/admin` (requires `admin.access`; see [RBAC](../../../docs/authorization.md)).

## File Descriptions

### `admin_renderer.go`
- Template renderer specifically for admin panel
- Renders full workspace pages and HTMX fragments
- Uses embedded files from `app/gojang/admin/views`
- Includes workspace template helpers for cells, drawer inputs, and field locking

### `admin_routes.go`
- Route definitions using chi router
- Applies authentication, workspace access, and audit middleware
- Workspace CRUD routes under `/t/{resource}`
- Legacy `/{model}` admin routes redirect into `/t/{resource}`

### `handler.go`
- HTTP handlers for workspace rendering, inline grid editing, drawer editing, and CRUD operations
- Context-aware database operations
- Smart HTMX response handling
- Error handling and validation

### `registry.go`
- Ent client discovery and model override system
- Reflection-based field discovery from Ent structs
- Field type detection (email, password, int, bool, time, text)
- Automatic readonly field marking (ID, CreatedAt, UpdatedAt)
- AdminOverrides for customization

### `models.go`
- Optional per-model admin overrides
- User password handling and Post author assignment hooks
- Auto-discovery remains the default for all Ent models

## Template System

### Base Template (`admin_base.html`)
- Separate from public site's `base.html`
- Admin-specific header with navigation
- Embedded HTMX 4 with the shared CSRF bootstrap, record drawer, and error target
- Custom admin styling

### Full Pages
- `admin_main.html`: Empty workspace fallback
- `workspace.html`: Resource sidebar, toolbar, and grid workspace

### Fragments
- `workspace_grid.partial.html`: Resource grid
- `grid_response.partial.html`: Grid and toolbar count as two HTMX partials
- `mutation.partial.html`: Grid and count refresh plus drawer dismissal
- `grid_cell.partial.html`: Inline editable cell
- `record_drawer.partial.html`: Create/edit drawer

### Requests and validation

Grid GETs and drawer GETs use separate `hx-sync` groups. The grid uses
`innerMorph`; inline cells use `outerMorph` with stable row and cell IDs.
Open or replace the drawer with `innerHTML` and close it with
`gojangCloseEditor('record-drawer')`. A successful drawer write refreshes the
latest grid selection, even when the filters or page changed while it was
pending.

Return HTTP 422 with the populated drawer or cell for validation errors.
Use the shared `#request-errors` target for request-wide failures.
See the [HTMX integration guide](../../../docs/htmx-patterns.md).

## Filtering, sorting, and search

The grid applies supported field filters and sorts in the database before
counting and paginating rows. Operations on display-formatted values may
still use the in-memory path. The grid uses generated Ent storage keys,
including custom column names. An explicit grid sort takes precedence over
the model's default order.

Search matches case-insensitive substrings across a model's configured text
fields and combines with the selected field filter. SQLite and PostgreSQL
databases encoded as UTF-8 or LATIN1 follow Go's lowercase rules. Other
PostgreSQL encodings follow the database's casing rules. Users search by
email and posts by subject or body.

To enable search for a model, add `SearchFields: []string{"Name", "Description"}`
to its `ModelRegistration`. Use the Go field names of visible Ent text fields.
Invalid, hidden, sensitive, relation, and virtual fields are rejected during
registration.

## Customization

### Override Model Display

Plain Ent models are discovered automatically from `*models.Client`; this is
only needed when the discovered admin resource needs display overrides:

```go
registry.RegisterModel(admin.ModelRegistration{
    ModelType: &models.Post{},
    Icon: "✎",
    NamePlural: "Blog Posts",
    HiddenFields: []string{"Slug"},
})
```

### Add Custom Fields

Add virtual or admin-only fields in a model override:

```go
registry.RegisterModel(admin.ModelRegistration{
    ModelType: &models.User{},
    CustomFields: []admin.FieldConfig{
        {Name: "Password", Type: admin.FieldTypePassword, Editable: true, Virtual: true},
    },
})
```

## Security

- **Requires authentication**: `RequireAuth` middleware
- **Workspace policy**: `admin.access` plus a view grant and per-action write grants. Only superusers can manage roles at `/admin/access`.
- **Audit logging**: All admin actions are logged
- **CSRF protection**: `nosurf` middleware on all forms

## Dependencies

- `github.com/go-chi/chi/v5` - Router
- `github.com/justinas/nosurf` - CSRF protection
- Gojang's `http/middleware` - Auth, audit, security
- Gojang's `models` - Ent database client


### Access control workspace

The superuser-only `/admin/access` route provides the Roles and User access
tabs, with server-side filters and 25-row pagination. `access_queries.go`
builds request-local list and drawer data; `roles.go` owns the serializable
mutation transaction. `views/workspace_sidebar.partial.html` is shared with
the resource workspace. The access list uses HTMX GET partials with the
`access-list` target; the deep-linked editors use native dialogs and
progressively enhanced forms. Keep all access queries and mutations behind
the existing superuser middleware. The role editor uses the generated model
namespaces and registered permission descriptions; do not hard-code an
application's permissions into the templates. See [Authorization](../../../docs/authorization.md).

## Workspace data management (0.8)

See the [admin workspace guide](../../../docs/admin-workspace.md) for typed
advanced filters, private saved views, bulk actions, CSV access and rollout.
Data management panels use the admin-scoped styles, and the contextual batch
bar reveals actions for a record selection or all matching records. Import
confirmation renders a scrollable sample table; review, success and validation
pages share the operation-card layout.
`workspace_query.go` validates the shared query criteria. `operations.go`
applies request-local capabilities and runs transactional actions using the
existing registry callbacks. `csv.go` supports bounded preview and streamed
export. `saved_views.go` owns the private, internal Ent model.
Configure `ModelRegistration.Operations` for approved scalar fields.
