package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Username        *string    `json:"username"`
	SucursalID      *int64     `json:"sucursal_id"`
	Activo          bool       `json:"activo"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
	Roles    []Role    `json:"roles,omitzero" model:"belongs_to_many"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) HasRole(ctx context.Context, role string) (bool, error) {
	return model.Query[User]().
		WhereEq("id", u.ID).
		WhereRelationEq("roles", "name", role).
		Exists(ctx)
}

// Super Admin pasa todas las verificaciones sin necesitar cada permiso asignado.
func (u *User) HasPermission(ctx context.Context, permission string) (bool, error) {
	if ok, err := u.HasRole(ctx, RoleSuperAdmin); err != nil || ok {
		return ok, err
	}

	return model.Query[User]().
		WhereEq("id", u.ID).
		WhereRelationEq("roles.permissions", "name", permission).
		Exists(ctx)
}

func Can(permission string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := user.HasPermission(ctx, permission)
		if err != nil {
			return err
		}

		return auth.Allow(ok && user.Activo)
	}
}
