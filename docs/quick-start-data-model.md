# Quick Start: Adding a Data Model

Build a Product model, a public listing, and HTMX 4 forms for authorized users.

This guide shows you how to add a simple Product model with 4 properties. Perfect for beginners!

**Estimated time:** 10 minutes ⚡

---

## Manual Setup (Learn the Details)

Follow these steps to understand how models are structured in Gojang:

---

## What We're Building

A Product model with:
- **Name** - product name
- **Price** - product price
- **Stock** - quantity available
- **Description** - product details

We'll create:
- ✅ Database schema
- ✅ CRUD handlers (Create, Read, Update, Delete)
- ✅ Routes
- ✅ Templates (views)
- ✅ Admin panel integration

---

## Step 1: Create the Schema

Create a new file `app/schema/product.go`:

```go
package schema

import (
	"time"
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type Product struct {
	ent.Schema
}

func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty(),

		field.Float("price").
			Positive(),

		field.Int("stock").
			Default(0),

		field.Text("description").
			Optional(),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}
```

---

## Step 2: Generate Database Code

Run these commands:

```bash
go generate ./app/gojang/models
```

This generates the Ent model code. By default, the web server applies the schema
at startup with Ent, including when you use the pure Go SQLite default. If your
app uses versioned SQL, follow the [migration workflow](taskfile-guide.md#versioned-migration-workflow)
before restarting the server.

---

## Step 3: Create Form Validation

Add to `app/views/forms/forms.go`:

```go
type ProductForm struct {
	Name        string  `form:"name" validate:"required"`
	Price       float64 `form:"price" validate:"required,gt=0"`
	Stock       int     `form:"stock" validate:"gte=0"`
	Description string  `form:"description"`
}
```

---

## Step 4: Create Handler

Create `app/products/products.handler.go`. This example uses a full navigation
after a successful write. The [posts handlers](../app/posts/posts.handler.go)
show how to refresh a list and close an editor in one HTMX response.

```go
package products

import (
    "math"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"
    "github.com/gojangframework/gojang/app/gojang/http/htmxresponse"
    "github.com/gojangframework/gojang/app/gojang/models"
    "github.com/gojangframework/gojang/app/gojang/models/product"
    "github.com/gojangframework/gojang/app/gojang/views/components"
    "github.com/gojangframework/gojang/app/gojang/views/renderers"
    "github.com/gojangframework/gojang/app/views/forms"
)

type ProductHandler struct {
    Client   *models.Client
    Renderer *renderers.Renderer
}

func NewProductHandler(client *models.Client, renderer *renderers.Renderer) *ProductHandler {
    return &ProductHandler{Client: client, Renderer: renderer}
}

func (h *ProductHandler) Index(w http.ResponseWriter, r *http.Request) {
    products, err := h.Client.Product.Query().Order(models.Desc(product.FieldCreatedAt)).All(r.Context())
    if err != nil {
        h.Renderer.RenderError(w, r, http.StatusInternalServerError, "Failed to load products")
        return
    }
    h.Renderer.Render(w, r, "products/index.html", &renderers.TemplateData{
        Data: map[string]any{
            "Products": products,
            "Editor": components.ModalData{
                ID: "product-editor", Title: "Product editor", ContentID: "product-editor-body",
                FocusFallback: "add-product",
            },
        },
    })
}

func (h *ProductHandler) New(w http.ResponseWriter, r *http.Request) {
    if r.Header.Get("HX-Request") != "true" {
        http.Redirect(w, r, "/products", http.StatusSeeOther)
        return
    }
    h.renderForm(w, r, http.StatusOK, &renderers.TemplateData{})
}

func (h *ProductHandler) Edit(w http.ResponseWriter, r *http.Request) {
    if r.Header.Get("HX-Request") != "true" {
        http.Redirect(w, r, "/products", http.StatusSeeOther)
        return
    }
    id, ok := h.productID(w, r)
    if !ok {
        return
    }
    p, err := h.Client.Product.Get(r.Context(), id)
    if err != nil {
        h.Renderer.RenderError(w, r, http.StatusNotFound, "Product not found")
        return
    }
    h.renderForm(w, r, http.StatusOK, &renderers.TemplateData{
        Data: map[string]interface{}{
            "ID": id, "Name": p.Name, "Price": p.Price,
            "Stock": p.Stock, "Description": p.Description,
        },
    })
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
    h.save(w, r, 0)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
    if id, ok := h.productID(w, r); ok {
        h.save(w, r, id)
    }
}

func (h *ProductHandler) save(w http.ResponseWriter, r *http.Request, id int) {
    if err := r.ParseForm(); err != nil {
        h.Renderer.RenderError(w, r, http.StatusBadRequest, "Invalid form")
        return
    }
    fields := r.PostForm
    price, priceErr := strconv.ParseFloat(fields.Get("price"), 64)
    stock, stockErr := strconv.Atoi(fields.Get("stock"))
    form := forms.ProductForm{
        Name: fields.Get("name"), Price: price, Stock: stock, Description: fields.Get("description"),
    }
    errors := forms.Validate(form)
    if priceErr != nil || math.IsNaN(price) || math.IsInf(price, 0) {
        errors["Price"] = "Enter a valid price"
    }
    if stockErr != nil {
        errors["Stock"] = "Enter a whole number"
    }
    if len(errors) > 0 {
        h.renderForm(w, r, http.StatusUnprocessableEntity, &renderers.TemplateData{
            Errors: errors,
            Data: map[string]interface{}{
                "ID": id, "Name": form.Name, "Price": fields.Get("price"),
                "Stock": fields.Get("stock"), "Description": form.Description,
            },
        })
        return
    }

    var err error
    if id == 0 {
        _, err = h.Client.Product.Create().
            SetName(form.Name).SetPrice(form.Price).SetStock(form.Stock).
            SetDescription(form.Description).Save(r.Context())
    } else {
        _, err = h.Client.Product.UpdateOneID(id).
            SetName(form.Name).SetPrice(form.Price).SetStock(form.Stock).
            SetDescription(form.Description).Save(r.Context())
    }
    if err != nil {
        h.Renderer.RenderError(w, r, http.StatusInternalServerError, "Failed to save product")
        return
    }
    redirectToProducts(w, r)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
    id, ok := h.productID(w, r)
    if !ok {
        return
    }
    if err := h.Client.Product.DeleteOneID(id).Exec(r.Context()); err != nil {
        h.Renderer.RenderError(w, r, http.StatusInternalServerError, "Failed to delete product")
        return
    }
    redirectToProducts(w, r)
}

func (h *ProductHandler) productID(w http.ResponseWriter, r *http.Request) (int, bool) {
    id, err := strconv.Atoi(chi.URLParam(r, "id"))
    if err != nil || id < 1 {
        h.Renderer.RenderError(w, r, http.StatusBadRequest, "Invalid product ID")
        return 0, false
    }
    return id, true
}

func (h *ProductHandler) renderForm(w http.ResponseWriter, r *http.Request, status int, data *renderers.TemplateData) {
    if data.Data == nil {
        data.Data = make(map[string]any)
    }
    title := "New Product"
    if id, _ := data.Data["ID"].(int); id != 0 {
        title = "Edit Product"
    }
    data.Data["EditorHeading"] = components.ModalHeadingData{
        ID: "product-editor-title", Title: title, CloseLabel: "Close",
    }
    name, _ := data.Data["Name"].(string)
    description, _ := data.Data["Description"].(string)
    data.Data["NameField"] = components.FieldData{
        ID: "product-name", Name: "name", Label: "Name", Value: name, Required: true,
    }
    data.Data["DescriptionField"] = components.FieldData{
        ID: "product-description", Name: "description", Label: "Description", Value: description,
    }
    err := htmxresponse.Render(w, status, func(out http.ResponseWriter) error {
        return h.Renderer.RenderPartial(out, r, "products/form.partial.html", data)
    })
    if err != nil {
        h.Renderer.RenderError(w, r, http.StatusInternalServerError, "Failed to render product form")
    }
}

func redirectToProducts(w http.ResponseWriter, r *http.Request) {
    if r.Header.Get("HX-Request") == "true" {
        w.Header().Set("HX-Redirect", "/products")
        w.WriteHeader(http.StatusOK)
        return
    }
    http.Redirect(w, r, "/products", http.StatusSeeOther)
}
```

The form targets its modal, so the HTTP 422 response replaces the form with its
submitted values and errors. Use the renderer's error helper for other failures
so HTMX leaves the form usable.

---

## Step 5: Create Routes

Create `app/products/products.route.go`:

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

	// Public routes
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

### Register in Main

Edit `app/cmd/web/main.go` and add these lines where other routes are registered:

```go
// Add this import:
// "github.com/gojangframework/gojang/app/products"

// Find this section (around line 150):
productHandler := products.NewProductHandler(client, publicRenderer)
r.Mount("/products", products.ProductRoutes(productHandler, sessionManager, client))
```

---

## Step 6: Create Templates

Create the `app/products/templates/` directory. The public base layout already
loads the embedded HTMX 4 scripts and supplies CSRF headers.

### Create `app/products/templates/index.html`

```html
{{define "title"}}Products{{end}}

{{define "content"}}
<div class="page-header">
    <h1>Products</h1>
    {{if can .Auth "products.create"}}
    <button id="add-product" type="button" class="gj-button" hx-get="/products/new"
            hx-target="#product-editor-body" hx-swap="innerHTML" hx-sync="#product-editor-body:replace">
        Add Product
    </button>
    {{end}}
</div>

{{if .Data.Products}}
<table class="table">
    <thead>
        <tr>
            <th>Name</th>
            <th>Price</th>
            <th>Stock</th>
            <th>Description</th>
            {{if or (can .Auth "products.update") (can .Auth "products.delete")}}<th>Actions</th>{{end}}
        </tr>
    </thead>
    <tbody>
        {{range .Data.Products}}
        <tr>
            <td>{{.Name}}</td>
            <td>${{printf "%.2f" .Price}}</td>
            <td>{{.Stock}}</td>
            <td>{{.Description}}</td>
            {{if or (can $.Auth "products.update") (can $.Auth "products.delete")}}
            <td>
                {{if can $.Auth "products.update"}}<button type="button" class="btn btn-secondary" hx-get="/products/{{.ID}}/edit"
                        hx-target="#product-editor-body" hx-swap="innerHTML" hx-sync="#product-editor-body:replace">
                    Edit
                </button>
                {{end}}{{if can $.Auth "products.delete"}}<button type="button" class="btn btn-danger" hx-delete="/products/{{.ID}}"
                        hx-target="#product-editor-body" hx-sync="this:drop" hx-disable="this"
                        hx-confirm="Delete this product?">
                    Delete
                </button>{{end}}
            </td>
            {{end}}
        </tr>
        {{end}}
    </tbody>
</table>
{{else}}
<p>No products found.</p>
{{end}}

{{template "gojang/modal" .Data.Editor}}
{{end}}
```

### Create `app/products/templates/form.partial.html`

```html
{{template "gojang/modal/header" .Data.EditorHeading}}
<form class="gj-dialog-body gj-stack"
    {{if .Data.ID}}hx-put="/products/{{.Data.ID}}"{{else}}hx-post="/products"{{end}}
    hx-target="#product-editor-body" hx-swap="innerHTML" hx-sync="this:drop"
    hx-disable="find button[type=submit]">
    <input type="hidden" name="csrf_token" value="{{.CSRFToken}}">

    {{if .Errors}}
    <ul class="gj-alert gj-alert--error" role="alert">
        {{range .Errors}}<li>{{.}}</li>{{end}}
    </ul>
    {{end}}

    {{template "gojang/text-input" .Data.NameField}}

    <div class="gj-field">
        <label class="gj-label" for="product-price">Price</label>
        <input class="gj-control" id="product-price" name="price" type="number" min="0.01"
            step="0.01" value="{{.Data.Price}}" required>
    </div>
    <div class="gj-field">
        <label class="gj-label" for="product-stock">Stock</label>
        <input class="gj-control" id="product-stock" name="stock" type="number" min="0"
            value="{{.Data.Stock}}" required>
    </div>

    {{template "gojang/textarea" .Data.DescriptionField}}

    <div class="gj-actions">
        <button type="submit" class="gj-button">Save Product</button>
        <button type="button" class="gj-button gj-button--secondary" data-gojang-close>Cancel</button>
    </div>
</form>
```

The delete button uses the shared CSRF header and sends the product ID in its URL.
For a DELETE that also needs inputs from a form, include them explicitly with
`hx-include`.

---

## Step 7: Confirm Admin Auto-Discovery

After `go generate ./app/gojang/models`, the generated `Product` client is
available on `*models.Client`, so the admin panel discovers it automatically.
No `app/gojang/admin/models.go` change is required for a plain resource.

Add a `registry.RegisterModel(ModelRegistration{...})` override only when you
need custom admin behavior, such as a different icon/name, curated list fields,
hidden or readonly fields, hooks, custom fields, or eager-loaded relationships.

That's it! The admin panel automatically handles CRUD operations at
`/admin/t/product`.

---

## Step 8: Test It!

1. **Restart the server:**
   ```bash
   task run
   ```

2. **Visit the products page:**
   - Public: http://localhost:8080/products
   - Admin: http://localhost:8080/admin/t/product

3. **Create a product:**
   - Log in as a verified user with product CRUD grants
   - Click "Add Product"
   - Fill the form
   - Click "Save Product"

---

## Next Steps

Want to learn more?

- **Add relationships** - Connect products to categories or users
- **Add images** - Upload product photos
- **Add pagination** - Handle large lists
- **Add search** - Filter products
- **Add validation** - Custom validation rules

See the [comprehensive guide](./creating-data-models.md) for advanced features.

---

## Quick Checklist

When adding a new model:

- [ ] Create schema in `app/schema/`
- [ ] Run `go generate ./app/gojang/models`
- [ ] Add form struct to `app/views/forms/forms.go`
- [ ] Create handler in `app/products/products.handler.go`
- [ ] Create routes in `app/products/products.route.go`
- [ ] Register routes in `app/cmd/web/main.go`
- [ ] Create templates in `app/products/templates/`
- [ ] Add an admin override in `app/gojang/admin/models.go` only if needed
- [ ] Test CRUD operations

---

## Troubleshooting

**Schema changes not applied?**
```bash
go generate ./app/gojang/models
```

**Templates not found?**
- Check files exist in `app/products/templates/`
- Restart the server

**404 error?**
- Check routes are registered in `main.go`
- Restart the server

**Form validation not working?**
- Check form struct has correct tags
- Check field names match HTML inputs

---

**Need help?** See the [full documentation](./creating-data-models.md) or [README](./README.md).

### Enable workspace data operations

For generated resources, advanced filters and private saved views are
available in the grid. Opt in to CSV and bulk operations with
`ModelRegistration.Operations`. See [the admin workspace guide](admin-workspace.md).
