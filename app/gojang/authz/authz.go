// Package authz resolves database grants into an immutable request principal.
package authz

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/permission"
	"github.com/gojangframework/gojang/app/gojang/models/role"
	"github.com/gojangframework/gojang/app/gojang/models/rolepermission"
	"github.com/gojangframework/gojang/app/gojang/models/userrole"
	"github.com/google/uuid"
)

const AdminAccess = "admin.access"
const UpdateOwn = "posts.update_own"
const DeleteOwn = "posts.delete_own"

var resources = models.ResourceKeys()
var catalog = map[string]string{}
var validKey = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)

func init() {
	for _, ns := range resources {
		for _, action := range []string{"view", "create", "update", "delete", "export", "import", "bulk_update", "bulk_delete"} {
			Register(ns+"."+action, action+" "+ns)
		}
	}
	Register(AdminAccess, "Open the workspace")
	Register(UpdateOwn, "Edit own posts")
	Register(DeleteOwn, "Delete own posts")
}

// Register custom actions during package initialization, before serving requests.
func Register(key, description string) {
	if _, exists := catalog[key]; exists || !validKey.MatchString(key) || strings.TrimSpace(description) == "" {
		panic("duplicate or invalid permission: " + key)
	}
	catalog[key] = description
}

func Keys() []string {
	keys := make([]string, 0, len(catalog))
	for k := range catalog {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func Description(key string) string { return catalog[key] }

func Resource(name string) string { return resources[name] }

type Principal struct {
	id     uuid.UUID
	root   bool
	grants map[string]bool
}
type principalKey struct{}

func From(ctx context.Context) *Principal { p, _ := ctx.Value(principalKey{}).(*Principal); return p }

func With(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func (p *Principal) Can(key string) bool {
	_, known := catalog[key]
	return p != nil && known && (p.root || p.grants[key])
}

func Can(ctx context.Context, key string) bool { return From(ctx).Can(key) }

func CanAny(ctx context.Context, keys ...string) bool {
	for _, k := range keys {
		if Can(ctx, k) {
			return true
		}
	}
	return false
}

func CanAll(ctx context.Context, keys ...string) bool {
	for _, k := range keys {
		if !Can(ctx, k) {
			return false
		}
	}
	return len(keys) > 0
}

func (p *Principal) Owns(owner uuid.UUID) bool { return p != nil && p.id == owner }

func (p *Principal) CanPost(action string, u *models.User) bool {
	if action != "update" && action != "delete" {
		return false
	}
	key := "posts." + action
	return p.Can(key) || (u != nil && p.Owns(u.ID) && p.Can(key+"_own"))
}

func (p *Principal) Effective() string {
	var keys []string
	for _, k := range Keys() {
		if p.Can(k) {
			keys = append(keys, k)
		}
	}
	return strings.Join(keys, ", ")
}

// Resolve reads all active grants in one SQL statement. Do not store this in a session.
func Resolve(ctx context.Context, c *models.Client, u *models.User) (*Principal, error) {
	if u == nil || !u.IsActive || !u.IsEmailVerified {
		return nil, nil
	}
	p := &Principal{id: u.ID, root: u.IsSuperuser, grants: make(map[string]bool)}
	if p.root {
		return p, nil
	}
	assigned := role.HasAssignmentsWith(
		userrole.UserID(u.ID),
		userrole.Or(userrole.ExpiresAtIsNil(), userrole.ExpiresAtGT(time.Now())),
	)
	keys, err := c.Permission.Query().Where(
		permission.IsActive(true),
		permission.HasGrantsWith(rolepermission.HasRoleWith(assigned)),
	).Select(permission.FieldKey).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("resolve permissions: %w", err)
	}
	for _, k := range keys {
		p.grants[k] = true
	}
	return p, nil
}
