package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// MetaVenta es lo que una sucursal se propone vender en un mes ("2026-12"). Se reparte por día según
// el peso de cada día de la semana (lunes a domingo); sin pesos, todos los días valen lo mismo. El
// food cost objetivo es el de la sucursal.
type MetaVenta struct {
	ID             int64            `json:"id"`
	SucursalID     int64            `json:"sucursal_id"`
	Mes            string           `json:"mes"`
	Monto          numeric.Decimal  `json:"monto"`
	TicketObjetivo *numeric.Decimal `json:"ticket_objetivo"`
	Pesos          *db.JSON[[]int]  `json:"pesos"`
	UserID         *int64           `json:"user_id"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`

	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
}

func (MetaVenta) TableName() string {
	return "metas_venta"
}

// PesosSemana son los pesos de lunes a domingo; iguales si la meta no los tiene.
func (m MetaVenta) PesosSemana() [7]int {
	pesos := [7]int{1, 1, 1, 1, 1, 1, 1}
	if m.Pesos == nil || len(m.Pesos.V) != 7 {
		return pesos
	}
	copy(pesos[:], m.Pesos.V)

	return pesos
}
