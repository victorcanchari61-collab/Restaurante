package models

import (
	"time"

	"go.laravel.com/date"
)

const (
	ReservaPendiente  = "pendiente"
	ReservaConfirmada = "confirmada"
	ReservaSentada    = "sentada"
	ReservaCancelada  = "cancelada"
	ReservaNoVino     = "no_vino"
)

var EstadosReserva = []string{ReservaPendiente, ReservaConfirmada, ReservaSentada, ReservaCancelada, ReservaNoVino}

// Una reserva ocupa su mesa este tiempo; dos reservas de la misma mesa no pueden cruzarse.
const MinutosReserva = 120

type Reserva struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	MesaID     *int64    `json:"mesa_id"`
	ClienteID  *int64    `json:"cliente_id"`
	UserID     *int64    `json:"user_id"`
	Nombre     string    `json:"nombre"`
	Telefono   *string   `json:"telefono"`
	Personas   int       `json:"personas"`
	Fecha      date.Date `json:"fecha"`
	Hora       string    `json:"hora"`
	Estado     string    `json:"estado"`
	Nota       *string   `json:"nota"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Mesa *Mesa `json:"mesa,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Reserva) TableName() string {
	return "reservas"
}

// Activa dice si la reserva aún cuenta: no fue cancelada, no faltó y no se sentó ya.
func (r Reserva) Activa() bool {
	return r.Estado == ReservaPendiente || r.Estado == ReservaConfirmada
}
