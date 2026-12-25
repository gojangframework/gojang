# Gojang Framework

Gojang is a Go web framework for building interactive, server-rendered
applications with HTMX. It includes reusable public UI components, built-in authentication, and a permission-controlled admin workspace generated from your Ent models.

[v0.8.0 changelog](CHANGELOG.md#v080-2026-12-25) ·
[Releases](https://github.com/gojangframework/gojang/releases) ·
[Release checks](https://github.com/gojangframework/gojang/actions/workflows/test.yml) ·
[Component gallery](https://gojangframework.github.io/components/) ·
[HTMX 4 upgrade guide](docs/htmx4-migration.md) ·
[PostgreSQL deployment](docs/deployment-guide.md#postgresql-release-workflow)

## Admin workspace in v0.8.0

Build richer management interfaces directly from Ent models with typed advanced
filters, private saved views, opt-in bulk actions and permission-controlled CSV
import/export. See the [admin workspace guide](docs/admin-workspace.md) for
configuration, limits and upgrade steps.

## Role-based access

Open **Admin → Access control** as a superuser to create roles, assign them to
users and inspect effective permissions. The workspace includes searchable role
and user tables, a CRUD permission matrix, role duplication, assignment previews
and grant attribution. Ent generation creates CRUD permission
keys. Assign `admin.access` plus model-specific grants for workspace access.
Read the [RBAC upgrade guide](docs/authorization.md) before updating an existing
app. The first sync migrates staff and ordinary users to explicit assignments.

## 🌟 Why Gojang?

- **AI Skills:** Start AI development from strong boilerplate, save time and tokens - Claude and Codex compatible
- **Batteries Included:** Authentication, admin panel, ORM, security - ready to go
- **HTMX 4** powers partial updates with server-rendered HTML.
- **Reusable public UI** saves development time with typed Go templates for forms, navigation, and dialogs. AI coding agents can reuse the documented APIs and generate less UI code.
- **Developer Joy:** Minimal boilerplate, maximum productivity
- **Type Safe:** Ent ORM catches errors at compile time
- **Deployment:** Versioned PostgreSQL migrations, startup schema checks, and structured logs
- **Easy to Learn:** Clear documentation and simple patterns

## ✨ Features

- 🔐 **Authentication & Authorization** - Built-in user system with sessions
- 👥 **User Management** - Complete user CRUD with permissions
- 🎛️ **Auto-Generated Admin Panel** - Automatic CRUD, advanced filters, private saved views, and optional CSV and bulk operations
- 📊 **Type-Safe ORM** - Powered by Ent with reflection-based queries
- 🎨 **HTML Templates** - Go templates with layouts and partials
- ⚡ **HTMX 4 Integration** - Dynamic interactions without heavy JavaScript
- 🛡️ **Security** - CSRF protection, rate limiting, and Argon2id password hashing
- 🎯 **Simple & Clean** - Minimal boilerplate, maximum productivity

## 🛠️ Technology Stack

| Technology | Purpose |
|------------|---------|
| **Go 1.26.0+** | Backend language |
| **HTMX 4** | Dynamic interactions from embedded assets |
| **Ent** | Type-safe ORM |
| **Chi** | HTTP router |
| **Custom CSS** | Clean, semantic styling |
| **SQLite (modernc.org/sqlite) / PostgreSQL** | Database |

## 📁 Project Structure

```
app/
├── cmd/               # Application commands
│   ├── component-gallery/ # Export rendered examples for the docs site
│   ├── permissions/
│   ├── migrate/
│   ├── seed/
│   └── web/
├── gojang/            # Framework core, admin, auth, models, renderers
├── pages/             # App-owned page handlers, routes, and templates
├── posts/             # App-owned post handlers, routes, and templates
└── views/
    ├── i18n/          # Public translation files
    ├── static/        # Public CSS, images, and bundled HTMX
    └── templates/     # Public pages and reusable components
```

## 🚀 Quick Start

Install the latest patch of a supported Go release (minimum 1.26.0).
SQLite ships with the application through the pure Go
driver, so building, running, testing, migrating, and seeding require no C compiler.
The example database URL is `sqlite://./dev.db`. Install [Task](https://taskfile.dev/installation/)
to follow the steps below.

1. **Clone the repository and open it:**
   ```bash
   git clone https://github.com/gojangframework/gojang.git
   cd gojang
   ```

2. **Copy environment file:**
   ```bash
   cp .env.example .env
   ```

   In PowerShell, use `Copy-Item .env.example .env`.

3. **Run the application:**
   ```bash
   task run
   ```

   If you installed Air, use `task dev` for live reload.

4. Open http://localhost:8080.

Ent creates the database schema on first run by default. For a new app that uses
versioned SQL migrations, set `AUTO_MIGRATE=false` in `.env` and run `task migrate` followed by `task permissions-sync`
before starting the web server.
See the [migration guide](docs/taskfile-guide.md#database-migration-commands).

## 🌱 First Admin Login (Seed)

Run `task seed` after Ent startup or `task migrate` has initialized the schema.
It prompts for the first admin account. For a complete example, follow the
[built-in Post model from admin CRUD to a PostgreSQL upgrade](docs/postgres-example.md).

## ⚒️ Installation

This project uses [Task](https://taskfile.dev/) for task automation (cross-platform alternative to Make).

### Install Task:

**macOS/Linux:**
```bash
go install github.com/go-task/task/v3/cmd/task@latest
```

Or using Homebrew:
```bash
brew install go-task
```

**Windows:**
```bash
go install github.com/go-task/task/v3/cmd/task@latest
```

Or using Chocolatey:
```bash
choco install go-task
```

For other installation methods, see the [official Task installation guide](https://taskfile.dev/installation/).

### Install Air (Optional - for live reload):

Air provides automatic reload when code changes, making development faster.

**All platforms:**
```bash
go install github.com/air-verse/air@latest
```

After installation, you can use `task dev` to run the server with live reload.

## 🔧 Development Commands

Run `task --list` to see all available tasks:

```bash
task dev              # Run server with live reload
task build            # Build the application
task test             # Run tests
task test-ui          # Run the HTMX browser suite after Playwright setup
task migrate          # Run database migrations
task permissions-list # Inspect registered permission keys
task permissions-check # Preview pending changes
task permissions-sync # Apply the permission catalog and initial assignments
task seed             # Seed database with initial data
task schema-gen       # Generate Ent code after schema changes
```

You can also build and test with Go directly using its default settings.

```bash
go build -o bin/web ./app/cmd/web
go test ./...
```

```powershell
go build -o bin/web.exe ./app/cmd/web
go test ./...
```

Use `go run ./app/cmd/web` to start the app directly and
`go generate ./app/gojang/models` after changing an Ent schema.

## 📚 Documentation

Ready to start building? Check out our comprehensive guides:

- **[Creating Static Pages](./docs/creating-static-pages.md)** - Add simple pages like About, Contact (~5 minutes)
- **[Creating Data Models](./docs/creating-data-models.md)** - Full CRUD with database models (~20 minutes)
- **[Public UI Components](./docs/public-components.md)** with template calls, typed data, and examples
- **[HTMX Integration Patterns](./docs/htmx-patterns.md)** - Master dynamic interactions with HTMX (~15 minutes)
- **[HTMX 4 Migration](./docs/htmx4-migration.md)** - Update existing templates, scripts, and deployment checks
- **[Documentation Index](./docs/README.md)** - Complete guide with all tutorials

### Quick Examples
```go
// 1. Create schema: app/schema/product.go
// 2. Generate: go generate ./app/gojang/models
// 3. Admin discovers Product from models.Client automatically
```

See the [documentation](./docs/) for detailed step-by-step guides!

## 🎯 Key Features

### Auto-Generated Admin Panel

Generate any Ent model and get a full admin interface automatically. Add a
`RegisterModel` override only when you need custom admin metadata or behavior:

```go
registry.RegisterModel(ModelRegistration{
    ModelType:      &models.Product{},
    Icon:           "📦",
    NamePlural:     "Products",
    ListFields:     []string{"ID", "Name", "Price"},
    SearchFields:   []string{"Name"},
    ReadonlyFields: []string{"ID", "CreatedAt"},
})
```

Includes:
- ✅ List view with sorting
- ✅ Create/Edit forms with validation
- ✅ Delete with confirmation
- ✅ Relationship handling
- ✅ Field filters and pagination
- ✅ Opt-in record search on text fields configured per model

### HTMX Integration

Gojang bundles HTMX 4.0.2 locally. See the [migration guide](docs/htmx4-migration.md)
for response contracts, browser tests, and upgrade instructions.

The public and admin layouts share CSRF handling. The app uses partial
responses to update post lists, editors, and admin grids.

### Reusable public components

Pass typed component data in `TemplateData.Data`. To render a submit button,
put `components.ButtonData{Text: "Save post", Type: "submit"}` at `Data.Save`
and call its named template inside the form.

```html
{{template "gojang/button" .Data.Save}}
```

Shared component files live under `app/views/templates/components/`. The public
layout loads the embedded CSS and JavaScript once, so components also work in
HTMX fragments. See the [component guide](docs/public-components.md) for examples
of validation, paginated lists, and dialogs.

### Type-Safe Database

Define schemas once, use everywhere:

```go
// Define schema
field.String("name").NotEmpty()
field.Float("price").Positive()

// Use with type safety
product := client.Product.Create().
    SetName("Widget").
    SetPrice(19.99).
    Save(ctx)
```

## 🤝 Contributing

Contributions are welcome. See the [contributor guide](CONTRIBUTING.md) before
opening a pull request. For questions, email
[gojangframework@gmail.com](mailto:gojangframework@gmail.com) or
[connect on LinkedIn](https://www.linkedin.com/in/harrychanhokim/).

## 📝 License

BSD 3-Clause "New" or "Revised" License

---
