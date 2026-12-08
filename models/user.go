package models

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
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
	PinHash         *string    `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
	Roles    []Role    `json:"roles,omitzero" model:"belongs_to_many"`
}

// MarshalJSON dice si tiene PIN para el acceso rápido, sin exponer el hash.
func (u User) MarshalJSON() ([]byte, error) {
	type user User
	return json.Marshal(struct {
		user
		TienePin bool `json:"tiene_pin"`
	}{user(u), u.PinHash != nil})
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Un PIN de 4 dígitos no resiste fuerza bruta con bcrypt por usuario, y además hay que
// buscar al usuario por su PIN: se guarda un HMAC con APP_KEY, único por usuario.
func HashPin(ctx context.Context, pin string) string {
	mac := hmac.New(sha256.New, []byte(config.From(ctx).App.Key))
	mac.Write([]byte(pin))

	return hex.EncodeToString(mac.Sum(nil))
}

func FindByPin(ctx context.Context, pin string) (*User, error) {
	user, err := model.Query[User]().
		WhereEq("activo", true).
		WhereEq("pin_hash", HashPin(ctx, pin)).
		First(ctx)

	return auth.Found(&user, err)
}

// Un usuario con sucursal asignada solo opera en ella; sin sucursal, en toda la cadena.
func (u *User) EnSucursal(sucursalID int64) bool {
	return u.SucursalID == nil || *u.SucursalID == sucursalID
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

func (u *User) PermissionNames(ctx context.Context) ([]string, error) {
	query := model.Query[Permission]().OrderBy("name")

	isSuperAdmin, err := u.HasRole(ctx, RoleSuperAdmin)
	if err != nil {
		return nil, err
	}
	if !isSuperAdmin {
		query = query.WhereRelationEq("roles.users", "id", u.ID)
	}

	permissions, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	names := make([]string, len(permissions))
	for i, p := range permissions {
		names[i] = p.Name
	}

	return names, nil
}

func Can(permission string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ok, err := user.HasPermission(ctx, permission)
		if err != nil {
			return err
		}

		if !ok || !user.Activo {
			return auth.Deny("No tienes permiso para realizar esta acción.")
		}

		return nil
	}
}
