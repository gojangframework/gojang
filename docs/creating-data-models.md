# Creating Pages with Data Models

This comprehensive guide shows you how to add a complete data model to your Gojang application, including database schema, CRUD operations, and admin panel integration.

> **🎉 Updated June 2026:** The admin panel now uses reflection for automatic CRUD operations!
> No more manual switch statements in `registry.go`, and no registration is needed for plain generated Ent models.

## Overview

Adding a new data model involves these steps:
1. Define the Ent schema
2. Generate the database code
3. Run migrations
4. Create handlers and routes
5. Create templates
6. Confirm admin auto-discovery, adding overrides only when needed

**Estimated time:** 10-15 minutes per model

---

## Example: Creating a "Product" Model

Let's build a complete Product catalog feature with full CRUD capabilities.

---

## Step 1: Define the Ent Schema

Ent is the ORM used by Gojang. Schemas are defined in `app/schema/`.

### Create `app/schema/product.go`

```go
package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Product holds the schema definition for the Product entity.
type Product struct {
	ent.Schema
}

// Fields of the Product.
func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(200),

		field.Text("description").
			Optional(),

		field.Float("price").
			Positive().
			Comment("Price in USD"),

		field.Int("stock").
			Default(0).
			NonNegative().
			Comment("Current inventory count"),

		field.String("sku").
			Unique().
			NotEmpty().
			MaxLen(100).
			Comment("Stock Keeping Unit"),

		field.Bool("is_active").
			Default(true).
			Comment("Whether product is visible to customers"),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Product (relationships).
func (Product) Edges() []ent.Edge {
	return []ent.Edge{
		// Product belongs to a User (creator)
		edge.From("creator", User.Type).
			Ref("products").
			Unique().
			Required(),
	}
}
```

### Update User Schema to Add Relationship

Edit `app/schema/user.go` and add the products edge:

```go
// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type),
		edge.To("products", Product.Type),  // ✅ Add this line
	}
}
```

### Field Type Reference

```go
// String fields
field.String("name").NotEmpty().MaxLen(255)
field.Text("description").Optional()

// Numeric fields
field.Int("quantity").Default(0)
field.Float("price").Positive()
field.Float32("rating").Min(0).Max(5)

// Boolean fields
field.Bool("is_active").Default(true)

// Time fields
field.Time("created_at").Default(time.Now).Immutable()
field.Time("expires_at").Optional()

// Enum fields
field.Enum("status").Values("draft", "published", "archived").Default("draft")

// JSON fields
field.JSON("metadata", map[string]interface{}{}).Optional()

// Unique constraints
field.String("email").Unique()

// Sensitive fields (excluded from JSON)
field.String("password_hash").Sensitive()
```

---

## Step 2: Generate Code and Migrate

### Generate Ent Code

```bash
go generate ./app/gojang/models
```

This creates:
- ✅ `product.go` - The Product model
- ✅ `product_create.go` - Create builder
- ✅ `product_update.go` - Update builder
- ✅ `product_query.go` - Query builder
- ✅ `product_delete.go` - Delete builder
- ✅ `product/product.go` - Predicates and constants

### Apply the Schema

For automatic migrations, run `task dev`. Ent applies the updated schema when the
web server starts. This works with the default pure Go SQLite connection and
with PostgreSQL.

For a database managed by versioned SQL, set `AUTO_MIGRATE=false` and create a
migration pair for each backend you use:

```bash
task migrate-create name=create_products
task migrate-create name=create_products dialect=postgres
```

Fill in the SQL under the corresponding `sqlite/` or `postgres/` directory.
Use the generated Ent schema for the column names, key types, constraints, and
indexes. The bundled user model has UUID keys. Apply the matching migration
with `task migrate` before starting the web server. See the
[Taskfile guide](taskfile-guide.md#database-migration-commands) for setup.

---

## Step 3: Create Form Validation Structs

Forms are defined in `app/views/forms/forms.go`.

### Add to `app/views/forms/forms.go`

```go
// ProductForm is used for creating/editing products
type ProductForm struct {
	Name        string  `form:"name" validate:"required,max=200"`
	Description string  `form:"description"`
	Price       float64 `form:"price" validate:"required,gt=0"`
	Stock       int     `form:"stock" validate:"gte=0"`
	SKU         string  `form:"sku" validate:"required,max=100"`
	IsActive    bool    `form:"is_active"`
}
```

### Validation Tags Reference

```go
validate:"required"              // Field cannot be empty
validate:"email"                 // Must be valid email
validate:"min=3,max=50"          // String length between 3-50
validate:"gte=0"                 // Number >= 0
validate:"gt=0"                  // Number > 0
validate:"oneof=draft published" // Must be one of these values
validate:"url"                   // Must be valid URL
validate:"alphanum"              // Only letters and numbers
```

---

## Step 4: Create Handlers

Start with the [working HTMX 4 CRUD handlers](quick-start-data-model.md#step-4-create-handler).
In this guide the Product schema also has a unique SKU, an active flag, and a
required creator relationship. Adapt the handlers as follows:

- Read `sku` and `is_active` from `r.PostForm`. Pass them into
  `forms.Validate(form)` with the other submitted fields and call
  `SetSKU(form.SKU)` and `SetIsActive(form.IsActive)` on both save builders.
- On create, call `SetCreator(middleware.GetUser(r.Context()))`. The protected
  route loads the current user. Keep the creator unchanged on edit.
- Query `WithCreator()` when the listing displays creator information. Use
  `Where(product.IsActiveEQ(true))` for a public listing of active products.
- Include SKU and active state in the initial editor values and HTTP 422
  validation responses. Use `TemplateData.Errors` for field errors, including
  duplicate SKUs, and preserve non-sensitive submitted values.

Use the [posts response pattern](htmx-patterns.md#multi-target-success-responses)
if the product list should refresh without reloading the page.

---

## Step 5: Create Routes

Routes are organized by feature. Create a new route file.

### Create `app/products/products.route.go`

```go
package products

import (
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"

	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
)

func ProductRoutes(handler *ProductHandler, sm *scs.SessionManager, client *models.Client) chi.Router {
	r := chi.NewRouter()

	// Public routes (anyone can view)
	r.Get("/", handler.Index)

	// Run task permissions-sync after generation and migration. Assign product grants.
	r.Group(func(auth chi.Router) {
		auth.Use(middleware.RequireAuth(sm, client))

		auth.With(middleware.RequirePermission("products.create")).Get("/new", handler.New)
		auth.With(middleware.RequirePermission("products.create")).Post("/", handler.Create)
		auth.With(middleware.RequirePermission("products.update")).Get("/{id}/edit", handler.Edit)
		auth.With(middleware.RequirePermission("products.update")).Put("/{id}", handler.Update)
		auth.With(middleware.RequirePermission("products.delete")).Delete("/{id}", handler.Delete)
	})

	return r
}
```

### Register Routes in Main Application

Edit `app/cmd/web/main.go` and add your routes:

```go
// Add this import:
// "github.com/gojangframework/gojang/app/products"

// Find the route registration section and add:
productHandler := products.NewProductHandler(client, publicRenderer)
r.Mount("/products", products.ProductRoutes(productHandler, sessionManager, client))
```

---

## Step 6: Create Templates

Use the [HTMX 4 template examples](quick-start-data-model.md#step-6-create-templates)
under `app/products/templates/`. Extend them with this model's fields:

- Add `SKU`, `IsActive`, and creator information to the listing as appropriate.
  Use the loaded creator edge only when it is present.
- Add a required `sku` text input and an `is_active` checkbox with
  `value="true"` to the shared form. Set `checked` from the current value on
  edit and from the submitted value on a 422 response, including when unchecked.
- Keep explicit request targets on the buttons and form. Keep the hidden CSRF
  token and use `data-gojang-close` on a cancel button inside the public dialog.

---

## Step 7: Confirm Admin Auto-Discovery

The admin panel provides an automatic CRUD interface for generated Ent models.
After `go generate ./app/gojang/models`, `Product` appears on `*models.Client`,
and the admin registry discovers it automatically. No `RegisterModel` entry is
required for a plain resource.

### Optional: Add an Admin Override

Use `app/gojang/admin/models.go` only when the discovered resource needs custom
admin behavior, such as curated list fields, hidden fields, hooks, custom
fields, or eager-loaded relationships:

```go
registry.RegisterModel(ModelRegistration{
	ModelType:      &models.Product{},
	Icon:           "📦",
	NamePlural:     "Products",
	ListFields:     []string{"ID", "Name", "Price", "Stock", "SKU", "IsActive"},
	ReadonlyFields: []string{"ID", "CreatedAt", "UpdatedAt"},

	// Eager load creator relationship.
	QueryModifier: func(ctx context.Context, query interface{}) interface{} {
		if q, ok := query.(*models.ProductQuery); ok {
			return q.WithCreator()
		}
		return query
	},
})
```

---

## Step 8: Test Your New Model

### 1. Restart the Server

```bash
go run ./app/cmd/web
```

### 2. Test Public Routes

- Visit http://localhost:8080/products
- Should see empty state or list of products

### 3. Test CRUD Operations

1. **Create:** Sign in with products.create, open `/products`, and click **Add Product**.
2. **List:** http://localhost:8080/products
3. **Edit:** Click "Edit" button
4. **Delete:** Click "Delete" button

### 4. Test Admin Panel

1. Visit http://localhost:8080/admin
2. Should see "Products 📦" in sidebar
3. Click to manage products via the admin workspace, or visit http://localhost:8080/admin/t/product directly

---

## Advanced Patterns

### Adding Search/Filter

```go
func (h *ProductHandler) Index(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	productQuery := h.Client.Product.Query().WithCreator()

	if query != "" {
		productQuery = productQuery.Where(
			models.Or(
				models.ProductNameContains(query),
				models.ProductSKUContains(query),
			),
		)
	}

	products, err := productQuery.All(r.Context())
	// ... rest of handler
}
```

### Adding Pagination

```go
page, _ := strconv.Atoi(r.URL.Query().Get("page"))
if page < 1 {
	page = 1
}
limit := 20
offset := (page - 1) * limit

products, err := h.Client.Product.Query().
	WithCreator().
	Limit(limit).
	Offset(offset).
	All(r.Context())

count, _ := h.Client.Product.Query().Count(r.Context())
totalPages := (count + limit - 1) / limit
```

### Adding Image Upload

1. **Add field to schema:**

```go
field.String("image_url").Optional()
```

2. **Handle file upload in handler:**

```go
file, header, err := r.FormFile("image")
if err == nil {
	defer file.Close()
	// Save file and get URL
	imageURL := saveUploadedFile(file, header)
	builder.SetImageURL(imageURL)
}
```

### Adding Soft Delete

```go
// In schema
field.Time("deleted_at").Optional().Nillable()

// In handler
_, err := h.Client.Product.UpdateOneID(id).
	SetDeletedAt(time.Now()).
	Save(r.Context())
```

---

## Complete Checklist

When adding a new model, use this checklist:

- [ ] Create Ent schema in `app/schema/`
- [ ] Add relationships to related schemas
- [ ] Run `go generate ./app/gojang/models`
- [ ] Create form struct in `app/views/forms/forms.go`
- [ ] Create handler in `app/products/products.handler.go`
- [ ] Create routes in `app/products/products.route.go`
- [ ] Register routes in `app/cmd/web/main.go`
- [ ] Create templates in `app/products/templates/`
- [ ] Confirm admin auto-discovery at `/admin/t/product`
- [ ] Add an override in `app/gojang/admin/models.go` only if needed
- [ ] ~~Add case statements in `app/gojang/admin/registry.go`~~ ✅ **No longer needed!**
- [ ] Test CRUD operations
- [ ] Test admin panel integration
- [ ] Add navigation links (optional)
- [ ] Add search/filter (optional)
- [ ] Add pagination (optional)

---

## Troubleshooting

### Build Errors After Schema Changes

```bash
go generate ./app/gojang/models
```

### Migration Fails

Check for:
- ✅ Unique constraints violated
- ✅ Foreign key relationships correct
- ✅ Field types compatible with database

### Handler Not Found

- ✅ Check handler is created in `app/products/products.handler.go`
- ✅ Check route is mounted in `app/cmd/web/main.go`
- ✅ Restart server after changes

### Template Not Rendering

- ✅ Check template exists in correct directory
- ✅ Check `{{define "title"}}` and `{{define "content"}}` exist
- ✅ Check field names match model struct

### Admin Panel Not Showing Model

- ✅ Run `go generate ./app/gojang/models` so the model appears on `*models.Client`
- ✅ ~~Check case statements added to all methods in `registry.go`~~ No longer needed!
- ✅ Verify model name matches Ent client field (e.g., `client.Product`)
- ✅ Restart server

---

## Next Steps

- ✅ **Read:** [Creating Static Pages](./creating-static-pages.md)
- ✅ **Learn:** [HTMX Integration Patterns](./htmx-patterns.md)
- ✅ **Explore:** Check existing models in `app/schema/` for more examples
- ✅ **Advanced:** [Ent Documentation](https://entgo.io/docs/getting-started)

---

## Quick Reference

| Step | File | Action |
|------|------|--------|
| 1. Schema | `app/schema/model.go` | Define fields and edges |
| 2. Generate | Terminal | `go generate ./app/gojang/models` |
| 3. Form | `app/views/forms/forms.go` | Add validation struct |
| 4. Handler | `app/products/products.handler.go` | Create CRUD handlers |
| 5. Routes | `app/products/products.route.go` | Define URL patterns |
| 6. Main | `app/cmd/web/main.go` | Register routes |
| 7. Templates | `app/products/templates/` | Create HTML views |
| 8. Admin | `/admin/t/{resource}` | Confirm auto-discovered workspace |
| 9. Admin override | `app/gojang/admin/models.go` | Optional `RegisterModel` customization |
| ~~10. Registry~~ | ~~`app/gojang/admin/registry.go`~~ | ~~Add case statements~~ ✅ **Removed!** |

---

### Enable workspace data operations

For generated resources, advanced filters and private saved views are
available in the grid. Opt in to CSV and bulk operations with
`ModelRegistration.Operations`. See [the admin workspace guide](admin-workspace.md).
