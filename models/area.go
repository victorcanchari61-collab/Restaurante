package models

import "time"

// Un área es un espacio dentro de una sucursal: un piso, la terraza, un salón.
type Area struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	Nombre     string    `json:"nombre"`
	Orden      int       `json:"orden"`
	Activo     bool      `json:"activo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
	Mesas    []Mesa    `json:"mesas,omitzero" model:"has_many"`
}
