package admin

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/db"
)

func TestTransactionalRegistryCallbacksRollback(t *testing.T) {
	c, err := db.NewClient("sqlite://" + filepath.ToSlash(filepath.Join(t.TempDir(), "bulk.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := t.Context()
	if err = db.AutoMigrate(ctx, c); err != nil {
		t.Fatal(err)
	}
	owner := c.User.Create().SetEmail("rollback@example.com").SetPasswordHash("test").SaveX(ctx)
	registry := NewRegistry(c)
	if err = registry.RegisterModel(ModelRegistration{ModelType: &models.Post{}, BeforeCreate: func(ctx context.Context, data map[string]interface{}) error {
		if data["Subject"] == "invalid" {
			return fmt.Errorf("hook rejected row")
		}
		data["AuthorID"] = owner.ID
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	cfg, _ := registry.Get("Post")
	tx, err := c.Tx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	txctx := context.WithValue(ctx, mutationClientKey{}, tx.Client())
	if _, err = cfg.CreateFunc(txctx, map[string]interface{}{"Subject": "valid", "Body": "Content"}); err != nil {
		t.Fatal(err)
	}
	if _, err = cfg.CreateFunc(txctx, map[string]interface{}{"Subject": "invalid", "Body": "Content"}); err == nil {
		t.Fatal("hook bypassed")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if count := c.Post.Query().CountX(ctx); count != 0 {
		t.Fatal("rollback left records")
	}
}
