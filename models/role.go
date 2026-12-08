package models

import "time"

const (
	RoleSuperAdmin = "Super Admin"
	RoleAdmin      = "Admin"
	RoleCajero     = "Cajero"
	RoleCocinero   = "Cocinero"
	RoleMesero     = "Mesero"
)

// Los roles del sistema no se eliminan ni se renombran: el código y los seeders los buscan por nombre.
var RolesDelSistema = []string{RoleSuperAdmin, RoleAdmin, RoleCajero, RoleCocinero, RoleMesero}

type Role struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Descripcion *string   `json:"descripcion"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
	Users       []User       `json:"users,omitzero" model:"belongs_to_many"`
	UsersCount  *int         `json:"users_count,omitzero" model:"count"`
}
