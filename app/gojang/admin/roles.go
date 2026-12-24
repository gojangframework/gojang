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
	"github.com/gojangframework/gojang/app/gojang/models/user"
	"github.com/gojangframework/gojang/app/gojang/models/userrole"
	"github.com/gojangframework/gojang/app/gojang/utils"
	"github.com/google/uuid"
)

type accessData struct {
	Roles     []*models.Role
	Users     []*models.User
	Selected  *models.Role
	Target    *models.User
	Grants    map[string]bool
	Assigned  map[uuid.UUID]bool
	Expired   map[uuid.UUID]bool
	Effective string
	Actions   map[string][]string
}

func (h *Handler) Access(w http.ResponseWriter, r *http.Request) {
	data, err := h.accessData(r)
	if err != nil {
		http.Error(w, "Could not load access settings", 500)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := h.Renderer.Render(w, r, "access.html", &TemplateData{Title: "Access control", Data: map[string]any{"Access": data}}); err != nil {
		utils.Errorw("access.render", "error", err)
	}
}

func (h *Handler) accessData(r *http.Request) (*accessData, error) {
	ctx := r.Context()
	d := &accessData{Grants: map[string]bool{}, Assigned: map[uuid.UUID]bool{}, Expired: map[uuid.UUID]bool{}, Actions: map[string][]string{}}
	for _, k := range authz.Keys() {
		ns, _, _ := strings.Cut(k, ".")
		d.Actions[ns] = append(d.Actions[ns], k)
	}
	var err error
	d.Roles, err = h.DB.Role.Query().Order(role.ByName()).WithGrants(func(q *models.RolePermissionQuery) { q.WithPermission() }).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, v := range d.Roles {
		if r.URL.Query().Get("role") == v.ID.String() {
			d.Selected = v
			for _, g := range v.Edges.Grants {
				d.Grants[g.Edges.Permission.Key] = true
			}
		}
	}
	d.Users, err = h.DB.User.Query().Select(user.FieldID, user.FieldEmail).Order(user.ByEmail()).All(ctx)
	if err != nil {
		return nil, err
	}
	if id, err := uuid.Parse(r.URL.Query().Get("user")); err == nil {
		d.Target, err = h.DB.User.Query().Where(user.ID(id)).WithRoleAssignments().Only(ctx)
		if err != nil {
			return nil, err
		}
		for _, a := range d.Target.Edges.RoleAssignments {
			if a.ExpiresAt == nil || a.ExpiresAt.After(time.Now()) {
				d.Assigned[a.RoleID] = true
			} else {
				d.Expired[a.RoleID] = true
			}
		}
		p, err := authz.Resolve(ctx, h.DB, d.Target)
		if err != nil {
			return nil, err
		}
		d.Effective = p.Effective()
	}
	return d, nil
}

var invalidAccess = errors.New("invalid access change")

func (h *Handler) ChangeAccess(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}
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
	http.Redirect(w, r, "/admin/access"+dest, http.StatusSeeOther)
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
