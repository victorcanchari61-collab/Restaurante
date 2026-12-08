package models

import "time"

const (
	MesaLibre     = "libre"
	MesaOcupada   = "ocupada"
	MesaReservada = "reservada"
	MesaPorCobrar = "por_cobrar"

	FormaCuadrada    = "cuadrada"
	FormaRectangular = "rectangular"
	FormaRedonda     = "redonda"
)

var (
	EstadosMesa = []string{MesaLibre, MesaOcupada, MesaReservada, MesaPorCobrar}
	FormasMesa  = []string{FormaCuadrada, FormaRectangular, FormaRedonda}
)

type Mesa struct {
	ID        int64     `json:"id"`
	AreaID    int64     `json:"area_id"`
	Numero    string    `json:"numero"`
	Capacidad int       `json:"capacidad"`
	Forma     string    `json:"forma"`
	PosicionX int       `json:"posicion_x"`
	PosicionY int       `json:"posicion_y"`
	Estado    string    `json:"estado"`
	UnidaA    *int64    `json:"unida_a"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Area *Area `json:"area,omitzero" model:"belongs_to"`
}

func (Mesa) TableName() string {
	return "mesas"
}
