package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Un área es un espacio dentro de una sucursal: un piso, la terraza, un salón. Un salón privado
// (Privado) se reserva entero, con su aforo; padre_id agrupa áreas ("Piso 2" y sus salones).
type Area struct {
	ID            int64            `json:"id"`
	SucursalID    int64            `json:"sucursal_id"`
	PadreID       *int64           `json:"padre_id"`
	Nombre        string           `json:"nombre"`
	Orden         int              `json:"orden"`
	Activo        bool             `json:"activo"`
	Privado       bool             `json:"privado"`
	Capacidad     *int             `json:"capacidad"`
	Alquiler      *numeric.Decimal `json:"alquiler"`
	ConsumoMinimo *numeric.Decimal `json:"consumo_minimo"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`

	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
	Padre    *Area     `json:"padre,omitzero" model:"belongs_to,foreign_key=padre_id"`
	Mesas    []Mesa    `json:"mesas,omitzero" model:"has_many"`
}
