package admin

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/adminsavedview"
	"github.com/google/uuid"
)

func (h *Handler) listSavedViews(r *http.Request, c *ModelConfig) []*models.AdminSavedView {
	u := middleware.GetUser(r.Context())
	if h.DB == nil || u == nil {
		return nil
	}
	rows, _ := h.DB.AdminSavedView.Query().Where(adminsavedview.UserID(u.ID), adminsavedview.Resource(resourceKey(c.Name))).Order(adminsavedview.ByName()).All(r.Context())
	return rows
}
func workspacePath(c *ModelConfig) string { return "/admin/t/" + strings.ToLower(c.Name) }

// Saved view state is versioned and resolved only for its owner and resource.
// Redirect to a normal query so HTMX and native navigation use identical state.
func (h *Handler) loadSavedView(w http.ResponseWriter, r *http.Request) bool {
	q := r.URL.Query()
	if !q.Has("saved_view") && len(q) > 0 {
		return false
	}
	c, err := h.visibleResource(r, chi.URLParam(r, "resource"))
	if err != nil {
		return false
	}
	u := middleware.GetUser(r.Context())
	if u == nil || h.DB == nil {
		return false
	}
	query := h.DB.AdminSavedView.Query().Where(adminsavedview.UserID(u.ID), adminsavedview.Resource(resourceKey(c.Name)))
	if q.Has("saved_view") {
		id, e := uuid.Parse(q.Get("saved_view"))
		if e != nil {
			http.Error(w, "Invalid saved view", 400)
			return true
		}
		query.Where(adminsavedview.ID(id))
	} else {
		query.Where(adminsavedview.IsDefault(true))
	}
	v, err := query.Only(r.Context())
	if models.IsNotFound(err) && !q.Has("saved_view") {
		return false
	}
	if err != nil {
		http.Error(w, "Saved view unavailable", 404)
		return true
	}
	if v.Version != 1 {
		http.Error(w, "Unsupported saved view version", 422)
		return true
	}
	values, err := url.ParseQuery(v.Config)
	if err != nil {
		http.Error(w, "Invalid saved view", 422)
		return true
	}
	clone := r.Clone(r.Context())
	clone.URL.RawQuery = values.Encode()
	if _, _, err = h.workspaceCriteria(clone, c); err != nil {
		http.Error(w, "Saved view contains unavailable criteria. Update or delete it from another grid view.", 422)
		return true
	}
	http.Redirect(w, r, workspacePath(c)+"?"+values.Encode(), http.StatusSeeOther)
	return true
}
func (h *Handler) SaveView(w http.ResponseWriter, r *http.Request) {
	c, ok := h.publicResourceConfig(w, r, "view")
	if !ok {
		return
	}
	u := middleware.GetUser(r.Context())
	if u == nil {
		http.Error(w, "Forbidden", 403)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	action := r.PostForm.Get("action")
	if (action == "create" || action == "rename" || action == "duplicate") && (name == "" || len(name) > 100) {
		http.Error(w, "View name must be 1–100 characters", 422)
		return
	}
	ctx := r.Context()
	tx, err := h.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		http.Error(w, "Could not save view", 500)
		return
	}
	defer tx.Rollback()
	owner, resource := adminsavedview.UserID(u.ID), adminsavedview.Resource(resourceKey(c.Name))
	var current *models.AdminSavedView
	if action != "create" {
		id, e := uuid.Parse(r.PostForm.Get("id"))
		if e != nil {
			http.Error(w, "Invalid view ID", 400)
			return
		}
		current, err = tx.AdminSavedView.Query().Where(owner, resource, adminsavedview.ID(id)).Only(ctx)
		if err != nil {
			http.Error(w, "Saved view unavailable", 404)
			return
		}
	}
	var config string
	if action == "create" || action == "update" {
		criteria, related, e := h.workspaceCriteria(r, c)
		if e != nil || related.Valid {
			http.Error(w, "Cannot save invalid or related filters", 422)
			return
		}
		_ = criteria
		q := r.URL.Query()
		for key := range q {
			switch key {
			case "view", "per_page", "fields", "q", "filter_field", "filter_op", "filter_value", "sort_field", "sort_dir", "adv_logic", "adv_field", "adv_op", "adv_value":
			default:
				delete(q, key)
			}
		}
		q.Del("page")
		q.Del("saved_view")
		q.Set("view", "grid")
		all := allWorkspaceFields(c)
		selected := parseSelectedGridFields(q["fields"], all, workspaceFields(c))
		ordered := orderedGridFields(all, workspaceFields(c), q["fields"], selected)
		q.Del("fields")
		for _, f := range ordered {
			q.Add("fields", f.Name)
		}
		config = q.Encode()
		if len(config) > 32768 {
			http.Error(w, "View too large", 422)
			return
		}
	}
	switch action {
	case "create", "duplicate":
		count, e := tx.AdminSavedView.Query().Where(owner, resource).Count(ctx)
		if e != nil || count >= 50 {
			http.Error(w, "Saved view limit reached", 422)
			return
		}
		if action == "duplicate" {
			config = current.Config
		}
		err = tx.AdminSavedView.Create().SetUserID(u.ID).SetResource(resourceKey(c.Name)).SetName(name).SetConfig(config).Exec(ctx)
	case "rename":
		err = tx.AdminSavedView.UpdateOneID(current.ID).SetName(name).Exec(ctx)
	case "update":
		err = tx.AdminSavedView.UpdateOneID(current.ID).SetConfig(config).SetVersion(1).Exec(ctx)
	case "delete":
		err = tx.AdminSavedView.DeleteOneID(current.ID).Exec(ctx)
	case "default":
		_, err = tx.AdminSavedView.Update().Where(owner, resource).SetIsDefault(false).Save(ctx)
		if err == nil {
			err = tx.AdminSavedView.UpdateOneID(current.ID).SetIsDefault(!current.IsDefault).Exec(ctx)
		}
	default:
		err = fmt.Errorf("invalid saved view action")
	}
	if err != nil {
		http.Error(w, "Could not save view. Check the name or retry.", 422)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "Could not commit view. Retry.", 409)
		return
	}
	http.Redirect(w, r, workspacePath(c)+"?"+string(currentGridQuery(r)), http.StatusSeeOther)
}
