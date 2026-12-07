package models

import "time"

const (
	RoleSuperAdmin = "Super Admin"
	RoleAdmin      = "Admin"
	RoleCajero     = "Cajero"
	RoleCocinero   = "Cocinero"
	RoleMesero     = "Mesero"
)

type Role struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
	Users       []User       `json:"users,omitzero" model:"belongs_to_many"`
}
