package admin

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/permission"
	"github.com/gojangframework/gojang/app/gojang/models/role"
	"github.com/gojangframework/gojang/app/gojang/models/rolepermission"
	"github.com/gojangframework/gojang/app/gojang/models/userrole"
	"github.com/gojangframework/gojang/app/gojang/utils"
	"github.com/google/uuid"
)

func (h *Handler) Access(w http.ResponseWriter, r *http.Request) {
	target := r.Header.Get("HX-Target")
	listOnly := r.Header.Get("HX-Request") == "true" && (target == "access-list" || target == "div#access-list")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "HX-Request, HX-Target")
	data, err := h.accessData(r, listOnly)
	if err != nil {
		if accessNotFound(err) {
			h.Renderer.RenderError(w, r, 404, "Role or account not found")
			return
		}
		utils.Errorw("access.load", "error", err)
		h.Renderer.RenderError(w, r, 500, "Could not load access settings")
		return
	}
	name := "access.html"
	values := map[string]any{"Access": data}
	if listOnly {
		name = "access_list.partial.html"
	} else {
		values["Resources"] = h.visibleResources(r)
	}
	if err := h.Renderer.Render(w, r, name, &TemplateData{Title: "Access control", Data: values}); err != nil {
		utils.Errorw("access.render", "error", err)
	}
}

var invalidAccess = errors.New("invalid access change")

func (h *Handler) ChangeAccess(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	actor := middleware.GetUser(r.Context())
	tx, err := h.DB.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		http.Error(w, "Access settings unavailable", 500)
		return
	}
	defer tx.Rollback()
	root, err := tx.User.Get(r.Context(), actor.ID)
	if err != nil || !root.IsSuperuser || !root.IsActive || !root.IsEmailVerified {
		http.Error(w, "Forbidden", 403)
		return
	}
	op := r.PostForm.Get("action")
	dest, err := applyAccess(r.Context(), tx.Client(), root.ID, r.PostForm)
	if errors.Is(err, invalidAccess) || models.IsNotFound(err) || models.IsConstraintError(err) || models.IsValidationError(err) {
		http.Error(w, "Invalid role or assignment", 400)
		return
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		utils.Errorw("access.failed", "actor", actor.ID, "error", err)
		http.Error(w, "Access change failed", 500)
		return
	}
	utils.Infow("access.changed", "actor", actor.ID, "action", op, "target", dest, "role", r.PostForm.Get("role"), "grants", r.PostForm["grant"])
	// Only reconstruct known list filters; never redirect to submitted URLs.
	q := parseAccessQuery(r.PostForm)
	if op == "assign" || op == "revoke" {
		q.Tab = "users"
	} else {
		q.Tab = "roles"
	}
	next := q.Values()
	if v, err := url.ParseQuery(strings.TrimPrefix(dest, "?")); err == nil {
		for k, values := range v {
			next[k] = values
		}
	}
	next.Set("notice", op)
	http.Redirect(w, r, "/admin/access?"+next.Encode(), http.StatusSeeOther)
}

func applyAccess(ctx context.Context, c *models.Client, actor uuid.UUID, f url.Values) (string, error) {
	op := f.Get("action")
	id, err := uuid.Parse(f.Get("role"))
	if op == "create" && f.Get("role") != "" {
		return "", invalidAccess
	}
	if op != "create" && err != nil {
		return "", invalidAccess
	}
	switch op {
	case "assign", "revoke":
		uid, err := uuid.Parse(f.Get("user"))
		if err != nil {
			return "", invalidAccess
		}
		if _, err := c.User.Get(ctx, uid); err != nil {
			return "", err
		}
		if _, err := c.Role.Get(ctx, id); err != nil {
			return "", err
		}
		dest := "?user=" + uid.String()
		_, err = c.UserRole.Delete().Where(userrole.UserID(uid), userrole.RoleID(id)).Exec(ctx)
		if err != nil || op == "revoke" {
			return dest, err
		}
		a := c.UserRole.Create().SetRoleID(id).SetUserID(uid).SetAssignedBy(actor)
		if raw := f.Get("expires"); raw != "" {
			t, err := time.Parse("2006-01-02", raw)
			if err != nil || !t.After(time.Now()) {
				return "", invalidAccess
			}
			a.SetExpiresAt(t)
		}
		return dest, a.Exec(ctx)
	case "create", "update", "delete":
	default:
		return "", invalidAccess
	}
	name := strings.TrimSpace(f.Get("name"))
	if op != "delete" {
		duplicate, err := c.Role.Query().Where(role.NameEqualFold(name), role.IDNEQ(id)).Exist(ctx)
		if err != nil {
			return "", err
		}
		if duplicate {
			return "", invalidAccess
		}
	}
	if op == "create" {
		v, err := c.Role.Create().SetName(name).SetSlug(uuid.NewString()).SetDescription(f.Get("description")).Save(ctx)
		if err != nil {
			return "", err
		}
		id = v.ID
	} else {
		v, err := c.Role.Get(ctx, id)
		if err != nil {
			return "", err
		}
		if v.IsSystem {
			return "", invalidAccess
		}
		if _, err := c.RolePermission.Delete().Where(rolepermission.RoleID(id)).Exec(ctx); err != nil {
			return "", err
		}
		if op == "delete" {
			used, err := c.UserRole.Query().Where(userrole.RoleID(id)).Exist(ctx)
			if err != nil {
				return "", err
			}
			if used {
				return "", invalidAccess
			}
			return "", c.Role.DeleteOneID(id).Exec(ctx)
		}
		if err := c.Role.UpdateOneID(id).SetName(name).SetDescription(f.Get("description")).Exec(ctx); err != nil {
			return "", err
		}
	}
	for _, key := range f["grant"] {
		if authz.Description(key) == "" {
			return "", invalidAccess
		}
		p, err := c.Permission.Query().Where(permission.Key(key), permission.IsActive(true)).Only(ctx)
		if err != nil {
			return "", err
		}
		if err := c.RolePermission.Create().SetRoleID(id).SetPermissionID(p.ID).Exec(ctx); err != nil {
			return "", err
		}
	}
	return "?role=" + id.String(), nil
}
