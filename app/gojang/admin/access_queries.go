package admin

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/permission"
	"github.com/gojangframework/gojang/app/gojang/models/role"
	"github.com/gojangframework/gojang/app/gojang/models/rolepermission"
	"github.com/gojangframework/gojang/app/gojang/models/user"
	"github.com/gojangframework/gojang/app/gojang/models/userrole"
	"github.com/google/uuid"
)

const accessPageSize = 25

type accessQuery struct {
	Tab, Search, Type, Status, RoleFilter, Sort string
	Page                                        int
}

func parseAccessQuery(v url.Values) accessQuery {
	q := accessQuery{Tab: "roles", Search: strings.TrimSpace(v.Get("q")), Page: 1}
	// Preserve the original deep links.
	if v.Get("tab") == "users" || v.Get("user") != "" {
		q.Tab = "users"
	}
	if runes := []rune(q.Search); len(runes) > 200 {
		q.Search = string(runes[:200])
	}
	switch v.Get("type") {
	case "system", "custom":
		q.Type = v.Get("type")
	}
	switch v.Get("status") {
	case "active", "inactive", "unverified", "superuser":
		q.Status = v.Get("status")
	}
	if id, e := uuid.Parse(v.Get("role_filter")); e == nil {
		q.RoleFilter = id.String()
	}
	if q.Tab == "roles" {
		switch v.Get("sort") {
		case "name_desc", "type", "users", "users_desc", "permissions", "permissions_desc":
			q.Sort = v.Get("sort")
		}
	} else {
		switch v.Get("sort") {
		case "email_desc", "status":
			q.Sort = v.Get("sort")
		}
	}
	if p, e := strconv.Atoi(v.Get("page")); e == nil && p > 0 {
		q.Page = p
	}
	return q
}

func (q accessQuery) Values() url.Values {
	v := url.Values{"tab": {q.Tab}}
	for k, s := range map[string]string{"q": q.Search, "type": q.Type, "status": q.Status, "role_filter": q.RoleFilter, "sort": q.Sort} {
		if s != "" {
			v.Set(k, s)
		}
	}
	if q.Page > 1 {
		v.Set("page", strconv.Itoa(q.Page))
	}
	return v
}
func (q accessQuery) URL() string { return "/admin/access?" + q.Values().Encode() }
func (q accessQuery) Link(k, v string) string {
	a := q.Values()
	a.Set(k, v)
	return "/admin/access?" + a.Encode()
}
func (q accessQuery) PageURL(p int) string    { q.Page = p; return q.URL() }
func (q accessQuery) SortURL(s string) string { q.Page = 1; q.Sort = s; return q.URL() }

type accessRoleRow struct {
	Role               *models.Role
	Users, Permissions int
}
type accessAssignment struct {
	Role     *models.Role
	Expired  bool
	Expiry   string
	Expiring bool
}
type accessUserRow struct {
	User        *models.User
	Assignments []accessAssignment
	Status      string
}
type accessData struct {
	Query                        accessQuery
	Total, PageCount, Start, End int
	RoleRows                     []accessRoleRow
	UserRows                     []accessUserRow
	RoleOptions                  []*models.Role
	RoleEditor                   *accessRoleEditor
	UserEditor                   *accessUserEditor
	Notice                       string
}

func (d *accessData) paginate(total int) {
	d.Total = total
	d.PageCount = max(1, (total+accessPageSize-1)/accessPageSize)
	d.Query.Page = min(d.Query.Page, d.PageCount)
	if total > 0 {
		d.Start = (d.Query.Page-1)*accessPageSize + 1
		d.End = min(total, d.Query.Page*accessPageSize)
	}
}

func (h *Handler) accessData(r *http.Request, listOnly bool) (*accessData, error) {
	ctx := r.Context()
	v := r.URL.Query()
	d := &accessData{Query: parseAccessQuery(v)}
	switch v.Get("notice") {
	case "create":
		d.Notice = "Role created."
	case "update":
		d.Notice = "Role updated."
	case "delete":
		d.Notice = "Role deleted."
	case "assign":
		d.Notice = "Role assigned."
	case "revoke":
		d.Notice = "Role revoked."
	}
	if d.Query.Tab == "roles" {
		if err := h.accessRoleList(ctx, d); err != nil {
			return nil, err
		}
		if !listOnly {
			switch {
			case v.Get("duplicate") != "":
				e, err := h.loadRoleEditor(ctx, v.Get("duplicate"), true)
				if err != nil {
					return nil, err
				}
				d.RoleEditor = e
			case v.Get("role") != "":
				e, err := h.loadRoleEditor(ctx, v.Get("role"), false)
				if err != nil {
					return nil, err
				}
				d.RoleEditor = e
			case v.Get("new") == "1":
				d.RoleEditor = buildRoleEditor(nil, false)
			}
		}
	} else {
		if err := h.accessUserList(ctx, d); err != nil {
			return nil, err
		}
		if !listOnly && v.Get("user") != "" {
			e, err := h.loadUserEditor(ctx, v.Get("user"), v.Get("preview"), d.RoleOptions)
			if err != nil {
				return nil, err
			}
			d.UserEditor = e
		}
	}
	return d, nil
}

func (h *Handler) accessRoleList(ctx context.Context, d *accessData) error {
	q := h.DB.Role.Query()
	if s := d.Query.Search; s != "" {
		q.Where(role.Or(role.NameContainsFold(s), role.DescriptionContainsFold(s)))
	}
	if t := d.Query.Type; t != "" {
		q.Where(role.IsSystem(t == "system"))
	}
	n, err := q.Clone().Count(ctx)
	if err != nil {
		return err
	}
	d.paginate(n)
	switch d.Query.Sort {
	case "name_desc":
		q.Order(role.ByName(sql.OrderDesc()))
	case "type":
		q.Order(role.ByIsSystem(sql.OrderDesc()), role.ByName())
	case "users":
		q.Order(role.ByAssignmentsCount(sql.OrderNullsFirst()), role.ByName())
	case "users_desc":
		q.Order(role.ByAssignmentsCount(sql.OrderDesc(), sql.OrderNullsLast()), role.ByName())
	case "permissions":
		q.Order(role.ByGrantsCount(sql.OrderNullsFirst()), role.ByName())
	case "permissions_desc":
		q.Order(role.ByGrantsCount(sql.OrderDesc(), sql.OrderNullsLast()), role.ByName())
	default:
		q.Order(role.ByName())
	}
	roles, err := q.Order(role.ByID()).Offset((d.Query.Page - 1) * accessPageSize).Limit(accessPageSize).All(ctx)
	if err != nil {
		return err
	}
	if len(roles) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(roles))
	for _, r := range roles {
		ids = append(ids, r.ID)
	}
	// Count all assignments (including expired, which prevent role deletion).
	type countRow struct {
		RoleID uuid.UUID `json:"role_id"`
		Count  int       `json:"count"`
	}
	var assignments, grants []countRow
	if err = h.DB.UserRole.Query().Where(userrole.RoleIDIn(ids...)).GroupBy(userrole.FieldRoleID).Aggregate(models.Count()).Scan(ctx, &assignments); err != nil {
		return err
	}
	if err = h.DB.RolePermission.Query().Where(rolepermission.RoleIDIn(ids...)).GroupBy(rolepermission.FieldRoleID).Aggregate(models.Count()).Scan(ctx, &grants); err != nil {
		return err
	}
	ac, gc := map[uuid.UUID]int{}, map[uuid.UUID]int{}
	for _, r := range assignments {
		ac[r.RoleID] = r.Count
	}
	for _, r := range grants {
		gc[r.RoleID] = r.Count
	}
	for _, r := range roles {
		d.RoleRows = append(d.RoleRows, accessRoleRow{r, ac[r.ID], gc[r.ID]})
	}
	return nil
}

func (h *Handler) accessUserList(ctx context.Context, d *accessData) error {
	q := h.DB.User.Query()
	if s := d.Query.Search; s != "" {
		q.Where(user.EmailContainsFold(s))
	}
	if id, err := uuid.Parse(d.Query.RoleFilter); err == nil {
		q.Where(user.HasRoleAssignmentsWith(userrole.RoleID(id)))
	}
	switch d.Query.Status {
	case "active":
		q.Where(user.IsActive(true), user.IsEmailVerified(true))
	case "inactive":
		q.Where(user.IsActive(false))
	case "unverified":
		q.Where(user.IsActive(true), user.IsEmailVerified(false))
	case "superuser":
		q.Where(user.IsSuperuser(true))
	}
	n, err := q.Clone().Count(ctx)
	if err != nil {
		return err
	}
	d.paginate(n)
	switch d.Query.Sort {
	case "email_desc":
		q.Order(user.ByEmail(sql.OrderDesc()))
	case "status":
		q.Order(user.ByIsActive(sql.OrderDesc()), user.ByIsEmailVerified(sql.OrderDesc()), user.ByEmail())
	default:
		q.Order(user.ByEmail())
	}
	users, err := q.Order(user.ByID()).Select(user.FieldID, user.FieldEmail, user.FieldIsActive, user.FieldIsEmailVerified, user.FieldIsSuperuser).
		WithRoleAssignments(func(a *models.UserRoleQuery) { a.WithRole() }).Offset((d.Query.Page - 1) * accessPageSize).Limit(accessPageSize).All(ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, u := range users {
		d.UserRows = append(d.UserRows, accessUserRow{u, assignmentsFor(u, now), accountStatus(u)})
	}
	// Only names/IDs for the filter and assignment picker, not every role's grants.
	d.RoleOptions, err = h.DB.Role.Query().Select(role.FieldID, role.FieldName, role.FieldIsSystem).Order(role.ByName(), role.ByID()).All(ctx)
	return err
}

func accountStatus(u *models.User) string {
	if !u.IsActive {
		return "Inactive"
	}
	if !u.IsEmailVerified {
		return "Unverified"
	}
	return "Active"
}
func assignmentsFor(u *models.User, now time.Time) []accessAssignment {
	var result []accessAssignment
	for _, a := range u.Edges.RoleAssignments {
		if a.Edges.Role == nil {
			continue
		}
		item := accessAssignment{Role: a.Edges.Role}
		if a.ExpiresAt != nil {
			item.Expiry = a.ExpiresAt.UTC().Format("Jan 2, 2006")
			item.Expired = !a.ExpiresAt.After(now)
			item.Expiring = !item.Expired && a.ExpiresAt.Before(now.Add(7*24*time.Hour))
		}
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Role.Name < result[j].Role.Name })
	return result
}

type accessGrant struct {
	Key, Label string
	Checked    bool
}
type accessPermissionRow struct {
	Resource string
	Cells    []accessGrant
}
type accessPermissionGroup struct {
	Name   string
	Grants []accessGrant
}
type accessRoleEditor struct {
	ID, Name, Description, Heading string
	System, Duplicating            bool
	AssignmentCount                int
	Count                          int
	Workspace                      []accessGrant
	Matrix                         []accessPermissionRow
	Ownership, Custom              []accessPermissionGroup
}

func accessLabel(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
func grantLabel(key string) string {
	if key == authz.AdminAccess {
		return "Access admin workspace"
	}
	return accessLabel(authz.Description(key))
}
func buildRoleEditor(r *models.Role, duplicate bool) *accessRoleEditor {
	return presentRoleEditor(r, duplicate, models.ResourceKeys(), authz.Keys(), authz.Description)
}

// presentRoleEditor uses the same catalog as the authorization engine. Injecting
// the catalog lets tests exercise application-sized schemas without global state.
func presentRoleEditor(r *models.Role, duplicate bool, resourceKeys map[string]string, keys []string, description func(string) string) *accessRoleEditor {
	e := &accessRoleEditor{Heading: "Create role", Duplicating: duplicate}
	checked := map[string]bool{}
	if r != nil {
		e.Name, e.Description = r.Name, r.Description
		if duplicate {
			e.Name = string([]rune(r.Name)[:min(75, len([]rune(r.Name)))]) + " copy"
			e.Heading = "Duplicate role"
		} else {
			e.ID = r.ID.String()
			e.System = r.IsSystem
			e.Heading = "Edit role"
			if e.System {
				e.Heading = "View system role"
			}
		}
		for _, g := range r.Edges.Grants {
			if p := g.Edges.Permission; p != nil && p.IsActive && description(p.Key) != "" {
				checked[p.Key] = true
			}
		}
	}
	e.Count = len(checked)
	grant := func(key string) accessGrant {
		label := accessLabel(description(key))
		if key == authz.AdminAccess {
			label = "Access admin workspace"
		}
		return accessGrant{key, label, checked[key]}
	}
	e.Workspace = []accessGrant{grant(authz.AdminAccess)}
	resources := map[string]bool{}
	for _, ns := range resourceKeys {
		resources[ns] = true
	}
	var namespaces []string
	for ns := range resources {
		namespaces = append(namespaces, ns)
	}
	sort.Strings(namespaces)
	used := map[string]bool{authz.AdminAccess: true}
	for _, ns := range namespaces {
		row := accessPermissionRow{Resource: accessLabel(ns)}
		for _, action := range []string{"view", "create", "update", "delete"} {
			k := ns + "." + action
			row.Cells = append(row.Cells, grant(k))
			used[k] = true
		}
		e.Matrix = append(e.Matrix, row)
	}
	ownership, custom := map[string][]accessGrant{}, map[string][]accessGrant{}
	for _, key := range keys {
		if used[key] {
			continue
		}
		ns, action, _ := strings.Cut(key, ".")
		if strings.HasSuffix(action, "_own") {
			ownership[ns] = append(ownership[ns], grant(key))
		} else {
			custom[ns] = append(custom[ns], grant(key))
		}
	}
	groups := func(m map[string][]accessGrant) []accessPermissionGroup {
		var keys []string
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var result []accessPermissionGroup
		for _, k := range keys {
			result = append(result, accessPermissionGroup{accessLabel(k), m[k]})
		}
		return result
	}
	e.Ownership, e.Custom = groups(ownership), groups(custom)
	return e
}

func (h *Handler) loadRoleEditor(ctx context.Context, raw string, duplicate bool) (*accessRoleEditor, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, invalidAccess
	}
	r, err := h.DB.Role.Query().Where(role.ID(id)).WithGrants(func(q *models.RolePermissionQuery) { q.WithPermission() }).Only(ctx)
	if err != nil {
		return nil, err
	}
	e := buildRoleEditor(r, duplicate)
	if !duplicate {
		e.AssignmentCount, err = h.DB.UserRole.Query().Where(userrole.RoleID(id)).Count(ctx)
	}
	return e, err
}

type accessEffective struct {
	Key, Label string
	Sources    []string
}
type accessPreview struct {
	Role           *models.Role
	Added, Already []accessGrant
}
type accessUserEditor struct {
	Target      *models.User
	Status      string
	Assignments []accessAssignment
	Available   []*models.Role
	Effective   []accessEffective
	Preview     *accessPreview
}

func (h *Handler) loadUserEditor(ctx context.Context, raw, preview string, options []*models.Role) (*accessUserEditor, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, invalidAccess
	}
	u, err := h.DB.User.Query().Where(user.ID(id)).Select(user.FieldID, user.FieldEmail, user.FieldIsActive, user.FieldIsEmailVerified, user.FieldIsSuperuser).
		WithRoleAssignments(func(q *models.UserRoleQuery) { q.WithRole() }).Only(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	e := &accessUserEditor{Target: u, Status: accountStatus(u), Assignments: assignmentsFor(u, now)}
	assigned := map[uuid.UUID]bool{}
	var active []uuid.UUID
	for _, a := range e.Assignments {
		assigned[a.Role.ID] = true
		if !a.Expired {
			active = append(active, a.Role.ID)
		}
	}
	for _, r := range options {
		if !assigned[r.ID] {
			e.Available = append(e.Available, r)
		}
	}
	p, err := authz.Resolve(ctx, h.DB, u)
	if err != nil {
		return nil, err
	}
	sources := map[string][]string{}
	if len(active) > 0 {
		grants, err := h.DB.RolePermission.Query().Where(rolepermission.RoleIDIn(active...), rolepermission.HasPermissionWith(permission.IsActive(true))).WithPermission().WithRole().All(ctx)
		if err != nil {
			return nil, err
		}
		for _, g := range grants {
			sources[g.Edges.Permission.Key] = append(sources[g.Edges.Permission.Key], g.Edges.Role.Name)
		}
	}
	for _, k := range authz.Keys() {
		if !p.Can(k) {
			continue
		}
		s := sources[k]
		if u.IsSuperuser {
			s = []string{"Superuser"}
		}
		sort.Strings(s)
		e.Effective = append(e.Effective, accessEffective{k, grantLabel(k), s})
	}
	if preview != "" {
		rid, err := uuid.Parse(preview)
		if err != nil || assigned[rid] {
			return nil, invalidAccess
		}
		r, err := h.DB.Role.Query().Where(role.ID(rid)).WithGrants(func(q *models.RolePermissionQuery) { q.WithPermission() }).Only(ctx)
		if err != nil {
			return nil, err
		}
		e.Preview = &accessPreview{Role: r}
		for _, g := range r.Edges.Grants {
			pg := g.Edges.Permission
			if pg == nil || !pg.IsActive || authz.Description(pg.Key) == "" {
				continue
			}
			item := accessGrant{Key: pg.Key, Label: grantLabel(pg.Key)}
			if p.Can(pg.Key) {
				e.Preview.Already = append(e.Preview.Already, item)
			} else {
				e.Preview.Added = append(e.Preview.Added, item)
			}
		}
		sort.Slice(e.Preview.Added, func(i, j int) bool { return e.Preview.Added[i].Key < e.Preview.Added[j].Key })
		sort.Slice(e.Preview.Already, func(i, j int) bool { return e.Preview.Already[i].Key < e.Preview.Already[j].Key })
	}
	return e, nil
}

func accessNotFound(err error) bool { return models.IsNotFound(err) || err == invalidAccess }
