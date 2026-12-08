package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Sucursal struct {
	ID        int64           `json:"id"`
	Nombre    string          `json:"nombre"`
	Direccion string          `json:"direccion"`
	Telefono  *string         `json:"telefono"`
	Horarios  *string         `json:"horarios"`
	Impuesto  numeric.Decimal `json:"impuesto"`
	Activo    bool            `json:"activo"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	Users      []User `json:"users,omitzero" model:"has_many"`
	UsersCount *int   `json:"users_count,omitzero" model:"count"`
	Areas      []Area `json:"areas,omitzero" model:"has_many"`
}

func (Sucursal) TableName() string {
	return "sucursales"
}
