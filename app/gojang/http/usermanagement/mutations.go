// Package usermanagement enforces the permissions shared by the user editors.
package usermanagement

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/gojangframework/gojang/app/gojang/http/middleware"
	"github.com/gojangframework/gojang/app/gojang/models"
	"github.com/gojangframework/gojang/app/gojang/models/user"
	"github.com/google/uuid"
)

var (
	errForbidden  = errors.New("only superusers can change superuser status or manage a superuser account")
	errLastActive = errors.New("at least one active superuser is required")
)

// PolicyStatus returns the HTTP status for a policy denial, or zero for other errors.
func PolicyStatus(err error) int {
	switch {
	case errors.Is(err, errForbidden):
		return http.StatusForbidden
	case errors.Is(err, errLastActive):
		return http.StatusConflict
	default:
		return 0
	}
}

// Create applies the user-management policy before saving a new user.
func Create(ctx context.Context, client *models.Client, configure func(*models.UserCreate) error) (*models.User, error) {
	var created *models.User
	err := inTransaction(ctx, client, func(users *models.UserClient, actor *models.User) error {
		create := users.Create()
		if err := configure(create); err != nil {
			return err
		}
		if superuser, _ := create.Mutation().IsSuperuser(); superuser && !actor.IsSuperuser {
			return errForbidden
		}
		var err error
		created, err = create.Save(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return created.Unwrap(), nil
}

// Update checks both the persisted user and the fields the editor will change.
func Update(ctx context.Context, client *models.Client, id uuid.UUID, configure func(*models.UserUpdateOne) error) (*models.User, error) {
	var updated *models.User
	err := inTransaction(ctx, client, func(users *models.UserClient, actor *models.User) error {
		target, err := users.Get(ctx, id)
		if err != nil {
			return err
		}
		update := users.UpdateOneID(id)
		if err := configure(update); err != nil {
			return err
		}
		superuser, changesSuperuser := update.Mutation().IsSuperuser()
		active, changesActive := update.Mutation().IsActive()
		if !actor.IsSuperuser && (target.IsSuperuser || (changesSuperuser && superuser)) {
			return errForbidden
		}
		if (changesSuperuser && !superuser) || (changesActive && !active) {
			if err := keepActiveSuperuser(ctx, users, target); err != nil {
				return err
			}
		}
		updated, err = update.Save(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated.Unwrap(), nil
}

// Delete protects superuser accounts and preserves the last active superuser.
func Delete(ctx context.Context, client *models.Client, id uuid.UUID) error {
	return inTransaction(ctx, client, func(users *models.UserClient, actor *models.User) error {
		target, err := users.Get(ctx, id)
		if err != nil {
			return err
		}
		if target.IsSuperuser && !actor.IsSuperuser {
			return errForbidden
		}
		if err := keepActiveSuperuser(ctx, users, target); err != nil {
			return err
		}
		return users.DeleteOneID(id).Exec(ctx)
	})
}

func keepActiveSuperuser(ctx context.Context, users *models.UserClient, target *models.User) error {
	if !target.IsActive || !target.IsSuperuser {
		return nil
	}
	exists, err := users.Query().Where(user.IDNEQ(target.ID), user.IsActiveEQ(true), user.IsSuperuserEQ(true)).Exist(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return errLastActive
	}
	return nil
}

func inTransaction(ctx context.Context, client *models.Client, mutate func(*models.UserClient, *models.User) error) error {
	sessionUser := middleware.GetUser(ctx)
	if sessionUser == nil {
		return errForbidden
	}
	// Concurrent removals must not both count the other's account as active.
	tx, err := client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	actor, err := tx.User.Get(ctx, sessionUser.ID)
	if models.IsNotFound(err) {
		return errForbidden
	}
	if err != nil {
		return err
	}
	if !actor.IsActive || !actor.IsEmailVerified || (!actor.IsStaff && !actor.IsSuperuser) {
		return errForbidden
	}
	if err := mutate(tx.User, actor); err != nil {
		return err
	}
	return tx.Commit()
}
