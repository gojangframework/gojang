package admin

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/google/uuid"
)

// WorkspaceOperations opts a generated resource into data movement and
// transactional batch mutations. Hooks must be safe inside a transaction.
type WorkspaceOperations struct {
	ExportFields, ImportFields, BulkEditableFields []string
	BulkDelete                                     bool
	ValidateImport                                 func(context.Context, map[string]interface{}) error
	Actions                                        []BulkAction
}
type BulkAction struct {
	Name, Label, Permission string
	Execute                 func(context.Context, *models.Client, []uuid.UUID) error
}

// validateOperations prevents misconfigured allowlists from silently exposing
// unexpected data or showing an action that cannot execute.
func validateOperations(c *ModelConfig) error {
	for _, entry := range []struct {
		names []string
		write bool
	}{{c.Operations.ExportFields, false}, {c.Operations.ImportFields, true}, {c.Operations.BulkEditableFields, true}} {
		seen := map[string]bool{}
		for _, name := range entry.names {
			if seen[name] || len(allowedFields(c, []string{name}, entry.write)) != 1 {
				return fmt.Errorf("invalid or duplicate operation field %s.%s", c.Name, name)
			}
			seen[name] = true
		}
	}
	if c.Internal && (c.CanSelect() || len(c.ImportFields()) > 0) {
		return fmt.Errorf("internal resources cannot expose workspace operations")
	}
	seen := map[string]bool{}
	for _, a := range c.Operations.Actions {
		if strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.Label) == "" || strings.TrimSpace(a.Permission) == "" || a.Execute == nil || seen[a.Name] {
			return fmt.Errorf("invalid or duplicate bulk action on %s", c.Name)
		}
		seen[a.Name] = true
	}
	if c.Name == "User" && (c.Operations.BulkDelete || len(c.Operations.BulkEditableFields) > 0 || len(c.Operations.ImportFields) > 0 || len(c.Operations.Actions) > 0) {
		return fmt.Errorf("User bulk mutations are not supported")
	}
	return nil
}

func allowedFields(c *ModelConfig, names []string, write bool) []FieldConfig {
	var result []FieldConfig
	for _, name := range names {
		f, ok := findField(c, name)
		if !ok || f.Hidden || f.Sensitive || f.Virtual || f.Relation || f.Column == "" || !f.Visible {
			continue
		}
		if write && (!canInlineEdit(f) || f.System) {
			continue
		}
		result = append(result, f)
	}
	return result
}
func (c *ModelConfig) ExportFields() []FieldConfig {
	return allowedFields(c, c.Operations.ExportFields, false)
}
func (c *ModelConfig) ImportFields() []FieldConfig {
	return allowedFields(c, c.Operations.ImportFields, true)
}
func (c *ModelConfig) BulkFields() []FieldConfig {
	return allowedFields(c, c.Operations.BulkEditableFields, true)
}
func (c *ModelConfig) CanSelect() bool {
	return len(c.ExportFields()) > 0 || len(c.BulkFields()) > 0 || c.Operations.BulkDelete || len(c.Operations.Actions) > 0
}
func (c *ModelConfig) CanBulk() bool {
	return len(c.BulkFields()) > 0 || c.Operations.BulkDelete || len(c.Operations.Actions) > 0
}
func restrictOperations(ctx context.Context, c *ModelConfig) {
	key := resourceKey(c.Name)
	o := c.Operations
	if c.newGridQuery == nil || !authz.Can(ctx, key+".export") {
		o.ExportFields = nil
	}
	// Users have a separate serializable mutation service and are not eligible.
	if c.Name == "User" || c.newGridQuery == nil || c.DenyCreate || !authz.Can(ctx, key+".import") {
		o.ImportFields = nil
	}
	if c.Name == "User" || c.newGridQuery == nil || c.DenyUpdate || !authz.Can(ctx, key+".bulk_update") {
		o.BulkEditableFields = nil
	}
	if c.Name == "User" || c.newGridQuery == nil || c.DenyDelete || !authz.Can(ctx, key+".bulk_delete") {
		o.BulkDelete = false
	}
	o.Actions = nil
	if c.Name != "User" && c.newGridQuery != nil {
		for _, a := range c.Operations.Actions {
			if a.Execute != nil && authz.Can(ctx, a.Permission) {
				o.Actions = append(o.Actions, a)
			}
		}
	}
	c.Operations = o
}

// Only a private, request-local context carries the transaction client.
type mutationClientKey struct{}

func (r *Registry) clientFor(ctx context.Context) *models.Client {
	if c, ok := ctx.Value(mutationClientKey{}).(*models.Client); ok {
		return c
	}
	return r.client
}
func (h *Handler) transaction(r *http.Request, fn func(context.Context, *models.Client) error) error {
	tx, err := h.DB.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c := tx.Client()
	ctx := context.WithValue(r.Context(), mutationClientKey{}, c)
	if err = fn(ctx, c); err != nil {
		return err
	}
	return tx.Commit()
}

const maxBulkRows = 500
const maxImportRows = 1000
const maxUploadBytes = 10 << 20

type pendingOperation struct {
	AllMatching                           bool
	Actor                                 uuid.UUID
	Resource, Action, Field, Value, Query string
	IDs                                   []uuid.UUID
	Rows                                  []map[string]interface{}
	Expires                               time.Time
	Bytes                                 int
}
type pendingOperations struct {
	mu    sync.Mutex
	items map[uuid.UUID]pendingOperation
}

func (p *pendingOperations) put(op pendingOperation) (uuid.UUID, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.items == nil {
		p.items = make(map[uuid.UUID]pendingOperation)
	}
	total := 0
	for id, v := range p.items {
		if time.Now().After(v.Expires) {
			delete(p.items, id)
		} else {
			total += v.Bytes
		}
	}
	if len(p.items) >= 64 || total+op.Bytes > 32<<20 {
		return uuid.Nil, fmt.Errorf("too many pending operations")
	}
	id := uuid.New()
	op.Expires = time.Now().Add(10 * time.Minute)
	p.items[id] = op
	return id, nil
}
func (p *pendingOperations) take(id, actor uuid.UUID, resource string) (pendingOperation, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	op, ok := p.items[id]
	if !ok || op.Actor != actor || op.Resource != resource || time.Now().After(op.Expires) {
		return pendingOperation{}, false
	}
	delete(p.items, id)
	return op, true
}
func parseIDs(raw []string) ([]uuid.UUID, error) {
	if len(raw) == 0 || len(raw) > maxBulkRows {
		return nil, fmt.Errorf("select 1–%d records", maxBulkRows)
	}
	seen := map[uuid.UUID]bool{}
	ids := make([]uuid.UUID, 0, len(raw))
	for _, v := range raw {
		id, err := uuid.Parse(v)
		if err != nil || id == uuid.Nil || seen[id] {
			return nil, fmt.Errorf("invalid or duplicate record ID")
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}
func (h *Handler) operationPreview(w http.ResponseWriter, r *http.Request, c *ModelConfig, op pendingOperation, count int) {
	u := middleware.GetUser(r.Context())
	if u == nil {
		http.Error(w, "Forbidden", 403)
		return
	}
	op.Actor = u.ID
	op.Resource = resourceKey(c.Name)
	op.Query = string(currentGridQuery(r))
	token, err := h.pending.put(op)
	if err != nil {
		http.Error(w, err.Error(), 429)
		return
	}
	sample := sampleRows(op.Rows)
	actionLabel := op.Action
	for _, a := range c.Operations.Actions {
		if op.Action == "custom:"+a.Name {
			actionLabel = a.Label
			break
		}
	}
	h.Renderer.Render(w, r, "operation_preview.html", &TemplateData{Title: "Review operation", Data: map[string]interface{}{
		"Config": c, "Token": token, "Action": op.Action, "ActionLabel": actionLabel,
		"Field": op.Field, "Value": op.Value, "Sample": sample, "SampleFields": previewFields(c, sample),
		"Count": count, "Query": template.URL(op.Query),
	}})
}
func (h *Handler) bulkAllowed(c *ModelConfig, action, field string) bool {
	switch action {
	case "delete":
		return c.Operations.BulkDelete
	case "update":
		for _, f := range c.BulkFields() {
			if f.Name == field {
				return true
			}
		}
		return false
	case "import":
		return len(c.ImportFields()) > 0
	default:
		for _, a := range c.Operations.Actions {
			if action == "custom:"+a.Name {
				return true
			}
		}
		return false
	}
}
func (h *Handler) BulkPreview(w http.ResponseWriter, r *http.Request) {
	c, ok := h.publicResourceConfig(w, r, "view")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if r.ParseForm() != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	action, field, value := r.PostForm.Get("action"), r.PostForm.Get("field"), r.PostForm.Get("value")
	if !h.bulkAllowed(c, action, field) || action == "import" {
		http.Error(w, "Forbidden", 403)
		return
	}
	var ids []uuid.UUID
	var err error
	all := r.PostForm.Get("bulk_scope") == "all"
	if all {
		ids, err = h.matchingIDs(r, c)
	} else {
		ids, err = parseIDs(r.PostForm["ids"])
	}
	if err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	if action == "update" {
		f, _ := findField(c, field)
		if _, err = parseOperationValue(f, value); err != nil {
			http.Error(w, err.Error(), 422)
			return
		}
	}
	for _, id := range ids {
		if _, err = c.QueryByID(r.Context(), id); err != nil {
			http.Error(w, "A selected record is unavailable", 422)
			return
		}
	}
	h.operationPreview(w, r, c, pendingOperation{Action: action, Field: field, Value: value, IDs: ids, AllMatching: all, Bytes: len(value) + len(ids)*16}, len(ids))
}
func (h *Handler) ExecuteOperation(w http.ResponseWriter, r *http.Request) {
	c, ok := h.publicResourceConfig(w, r, "view")
	if !ok {
		return
	}
	u := middleware.GetUser(r.Context())
	if u == nil {
		http.Error(w, "Forbidden", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if r.ParseForm() != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	token, err := uuid.Parse(r.PostForm.Get("token"))
	if err != nil {
		http.Error(w, "Invalid confirmation", 422)
		return
	}
	op, ok := h.pending.take(token, u.ID, resourceKey(c.Name))
	if !ok {
		http.Error(w, "Confirmation expired or already used", 409)
		return
	}
	if !h.bulkAllowed(c, op.Action, op.Field) {
		http.Error(w, "Forbidden", 403)
		return
	}
	count := len(op.IDs)
	err = h.transaction(r, func(ctx context.Context, client *models.Client) error {
		// Re-resolve grants inside the mutation transaction.
		actor, err := client.User.Get(ctx, u.ID)
		if err != nil || !actor.IsActive {
			return fmt.Errorf("actor unavailable")
		}
		principal, err := authz.Resolve(ctx, client, actor)
		if err != nil {
			return err
		}
		ctx = authz.With(ctx, principal)
		cfg, e := h.visibleResource(r.WithContext(ctx), c.Name)
		if e != nil || !principal.Can(authz.AdminAccess) || !h.bulkAllowed(cfg, op.Action, op.Field) {
			return fmt.Errorf("permission changed")
		}
		if op.Action == "import" {
			count = len(op.Rows)
			for i, row := range op.Rows {
				// Recheck field policy after confirmation. Hooks may mutate each map.
				for k := range row {
					valid := false
					for _, f := range cfg.ImportFields() {
						if f.Name == k {
							valid = true
						}
					}
					if !valid {
						return fmt.Errorf("import field unavailable")
					}
				}
				if _, e := cfg.CreateFunc(ctx, row); e != nil {
					return &importRowError{row: i + 2, err: e}
				}
			}
			return nil
		}
		if op.AllMatching {
			req := r.Clone(ctx)
			q, e := url.ParseQuery(op.Query)
			if e != nil {
				return e
			}
			req.URL.RawQuery = q.Encode()
			ids, e := h.matchingIDs(req, cfg)
			if e != nil || !sameIDs(ids, op.IDs) {
				return fmt.Errorf("selection changed")
			}
		}
		for _, id := range op.IDs {
			if _, e := cfg.QueryByID(ctx, id); e != nil {
				return fmt.Errorf("selection changed")
			}
		}
		switch op.Action {
		case "delete":
			for _, id := range op.IDs {
				if e := cfg.DeleteFunc(ctx, id); e != nil {
					return e
				}
			}
		case "update":
			f, _ := findField(cfg, op.Field)
			v, e := parseOperationValue(f, op.Value)
			if e != nil {
				return e
			}
			for _, id := range op.IDs {
				if e := cfg.UpdateFunc(ctx, id, map[string]interface{}{op.Field: v}); e != nil {
					return e
				}
			}
		default:
			for _, a := range cfg.Operations.Actions {
				if op.Action == "custom:"+a.Name {
					return a.Execute(ctx, client, op.IDs)
				}
			}
			return fmt.Errorf("unknown action")
		}
		return nil
	})
	middleware.NewAuditLogger().LogAction(u.ID, u.Email, op.Action, c.Name, r.RemoteAddr, r.UserAgent(), err == nil, fmt.Sprintf("records=%d", count))
	if err != nil {
		var rowErr *importRowError
		if errors.As(err, &rowErr) {
			http.Error(w, fmt.Sprintf("Import rolled back. CSV data row %d failed schema or mutation validation. Correct the file and preview again.", rowErr.row), 422)
		} else {
			http.Error(w, "Operation rolled back. Check the current data and permissions, then preview again.", 422)
		}
		return
	}
	h.Renderer.Render(w, r, "operation_result.html", &TemplateData{Title: "Operation complete", Data: map[string]interface{}{"Config": c, "Query": template.URL(op.Query), "Count": count, "Action": strings.TrimPrefix(op.Action, "custom:")}})
}

// matchingIDs uses exactly the grid predicates, rejects memory fallback and
// snapshots a bounded set of UUIDs for confirmation.
func (h *Handler) matchingIDs(r *http.Request, c *ModelConfig) ([]uuid.UUID, error) {
	criteria, related, err := h.workspaceCriteria(r, c)
	if err != nil {
		return nil, err
	}
	if c.newGridQuery == nil {
		return nil, fmt.Errorf("database query required")
	}
	if criteria.filter.Valid {
		_, ok, e := gridFilterPredicate(criteria.filter, related.Valid)
		if e != nil || !ok {
			return nil, fmt.Errorf("use advanced filters for this action")
		}
	}
	// Ordering cannot affect membership. Ignore display-only sorting.
	criteria.sort = GridSort{}
	rows, count, err := h.queryWorkspaceRecords(r, c, criteria, related, maxBulkRows+1, 0)
	if err != nil {
		return nil, err
	}
	if count == 0 || count > maxBulkRows || len(rows) != count {
		return nil, fmt.Errorf("all matching selection must contain 1–%d records", maxBulkRows)
	}
	raw := make([]string, 0, len(rows))
	for _, row := range rows {
		raw = append(raw, getIDValue(row))
	}
	return parseIDs(raw)
}
func sameIDs(a, b []uuid.UUID) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range a {
		seen[id] = true
	}
	for _, id := range b {
		if !seen[id] {
			return false
		}
	}
	return true
}

func sampleRows(rows []map[string]interface{}) []map[string]interface{} {
	if len(rows) > 5 {
		return rows[:5]
	}
	return rows
}

type importRowError struct {
	row int
	err error
}

func (e *importRowError) Error() string { return fmt.Sprintf("import row %d: %v", e.row, e.err) }
func (e *importRowError) Unwrap() error { return e.err }

// previewFields follows the resource's import-field order and includes only
// fields present in the mapped sample, including false and zero values.
func previewFields(c *ModelConfig, sample []map[string]interface{}) []FieldConfig {
	var fields []FieldConfig
	for _, field := range c.ImportFields() {
		for _, row := range sample {
			if _, present := row[field.Name]; present {
				fields = append(fields, field)
				break
			}
		}
	}
	return fields
}
