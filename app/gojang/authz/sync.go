package authz

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/role"
	"github.com/gojangframework/gojang/app/gojang/models/rolepermission"
	"github.com/gojangframework/gojang/app/gojang/models/user"
	"github.com/gojangframework/gojang/app/gojang/models/userrole"
	"github.com/google/uuid"
)

const Member = "member"
const Legacy = "legacy-staff"

var defaults = map[string][]string{
	Member: {"posts.create", UpdateOwn, DeleteOwn},
	Legacy: {AdminAccess, "posts.view", "posts.create", "posts.update", "posts.delete", "users.view", "users.create", "users.update", "users.delete"},
}

// Sync creates system roles only on first install. Subsequent runs never restore revoked grants.
func Sync(ctx context.Context, c *models.Client, preview bool) ([]string, error) {
	tx, err := c.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.Permission.Query().All(ctx)
	if err != nil {
		return nil, err
	}
	ids := map[string]uuid.UUID{}
	var changes []string
	for _, row := range rows {
		_, active := catalog[row.Key]
		if row.IsActive != active {
			// A retired permission must never silently revive old assignments.
			if !active {
				if _, err := tx.RolePermission.Delete().Where(rolepermission.PermissionID(row.ID)).Exec(ctx); err != nil {
					return nil, err
				}
			}
			changes = append(changes, fmt.Sprintf("%s active=%t", row.Key, active))
			if err := tx.Permission.UpdateOne(row).SetIsActive(active).Exec(ctx); err != nil {
				return nil, err
			}
		}
		ids[row.Key] = row.ID
	}
	for _, key := range Keys() {
		if _, ok := ids[key]; !ok {
			p, err := tx.Permission.Create().SetKey(key).Save(ctx)
			if err != nil {
				return nil, err
			}
			ids[key] = p.ID
			changes = append(changes, "add "+key)
		}
	}
	for _, slug := range []string{Member, Legacy} {
		exists, err := tx.Role.Query().Where(role.Slug(slug)).Exist(ctx)
		if err != nil {
			return nil, err
		}
		if exists {
			continue
		}
		r, err := tx.Role.Create().SetName(map[string]string{Member: "Member", Legacy: "Legacy staff"}[slug]).SetSlug(slug).SetIsSystem(true).Save(ctx)
		if err != nil {
			return nil, err
		}
		changes = append(changes, "create "+slug)
		for _, key := range defaults[slug] {
			if _, ok := catalog[key]; !ok {
				continue
			}
			if err := tx.RolePermission.Create().SetRoleID(r.ID).SetPermissionID(ids[key]).Exec(ctx); err != nil {
				return nil, err
			}
		}
		users, err := tx.User.Query().Where(user.IsSuperuser(false), user.IsStaff(slug == Legacy)).Select(user.FieldID).All(ctx)
		if err != nil {
			return nil, err
		}
		for _, u := range users {

			changes = append(changes, fmt.Sprintf("assign %s to %s", slug, u.ID))
			if err := tx.UserRole.Create().SetRoleID(r.ID).SetUserID(u.ID).Exec(ctx); err != nil {
				return nil, err
			}
		}
	}
	if preview {
		return changes, nil
	}
	return changes, tx.Commit()
}

func AssignMember(ctx context.Context, c *models.Client, id uuid.UUID) error {
	r, err := c.Role.Query().Where(role.Slug(Member)).Only(ctx)
	if err != nil {
		return err
	}
	return c.UserRole.Create().SetUserID(id).SetRoleID(r.ID).Exec(ctx)
}

func RemoveAssignments(ctx context.Context, c *models.Client, id uuid.UUID) error {
	_, err := c.UserRole.Delete().Where(userrole.UserID(id)).Exec(ctx)
	return err
}
