package models

import (
	"context"
	"crypto/rand"
	"time"
)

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
	ID        int64  `json:"id"`
	AreaID    int64  `json:"area_id"`
	Numero    string `json:"numero"`
	Capacidad int    `json:"capacidad"`
	Forma     string `json:"forma"`
	PosicionX int    `json:"posicion_x"`
	PosicionY int    `json:"posicion_y"`
	Estado    string `json:"estado"`
	UnidaA    *int64 `json:"unida_a"`
	// El token del código QR de la mesa: quien lo tiene puede pedir desde la carta.
	QrToken   *string   `json:"-"`
	QrActivo  bool      `json:"qr_activo" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Area *Area `json:"area,omitzero" model:"belongs_to"`
}

func (Mesa) TableName() string {
	return "mesas"
}

// Creating le da a cada mesa nueva su token de carta QR.
func (m *Mesa) Creating(context.Context) error {
	if m.QrToken == nil {
		m.QrToken = new(NuevoTokenQR())
	}

	return nil
}

// NuevoTokenQR es un token imposible de adivinar para la URL pública de la carta.
func NuevoTokenQR() string {
	return rand.Text()
}
