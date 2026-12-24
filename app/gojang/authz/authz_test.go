package authz_test

import (
	"testing"
	"time"

	"github.com/gojangframework/gojang/app/gojang/authz"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/db"
	"github.com/gojangframework/gojang/app/gojang/models/role"
	"github.com/gojangframework/gojang/app/gojang/models/userrole"
)

func TestSyncResolveRevoke(t *testing.T) {
	ctx := t.Context()
	c, err := db.NewClient("sqlite://" + t.TempDir() + "/roles.db")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := db.AutoMigrate(ctx, c); err != nil {
		t.Fatal(err)
	}
	u := c.User.Create().SetEmail("editor@example.org").SetPasswordHash("fixture").SetIsEmailVerified(true).SaveX(ctx)
	if diff, err := authz.Sync(ctx, c, true); err != nil || len(diff) == 0 || c.Role.Query().CountX(ctx) != 0 {
		t.Fatalf("preview wrote data or missed changes: %v", err)
	}
	if _, err := authz.Sync(ctx, c, false); err != nil {
		t.Fatal(err)
	}
	resolve := func() *authz.Principal {
		p, err := authz.Resolve(ctx, c, u)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if p := resolve(); !p.CanPost("update", u) || p.CanPost("delete", &models.User{}) || p.Can(authz.AdminAccess) {
		t.Fatal("member scope")
	}
	staff := c.Role.Query().Where(role.Slug(authz.Legacy)).OnlyX(ctx)
	a := c.UserRole.Create().SetUserID(u.ID).SetRoleID(staff.ID).SaveX(ctx)
	if !authz.CanAll(authz.With(ctx, resolve()), authz.AdminAccess, authz.UpdateOwn) {
		t.Fatal("role union")
	}
	c.UserRole.UpdateOne(a).SetExpiresAt(time.Now().Add(-time.Hour)).SaveX(ctx)
	if resolve().Can(authz.AdminAccess) {
		t.Fatal("expired assignment")
	}
	c.UserRole.Delete().Where(userrole.UserID(u.ID)).ExecX(ctx)
	if diff, err := authz.Sync(ctx, c, false); err != nil || len(diff) != 0 || resolve().Can(authz.UpdateOwn) {
		t.Fatal("sync restored revoked grant")
	}
	u.IsSuperuser = true
	if resolve().Can("unknown.key") || !resolve().Can("users.update") {
		t.Fatal("superuser catalog")
	}
	u.IsActive = false
	if resolve().Can("users.view") {
		t.Fatal("inactive superuser")
	}
	if authz.Can(ctx, authz.AdminAccess) {
		t.Fatal("anonymous grant")
	}
}
