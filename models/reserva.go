package models

import (
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	ReservaPendiente  = "pendiente"
	ReservaConfirmada = "confirmada"
	ReservaSentada    = "sentada"
	ReservaCancelada  = "cancelada"
	ReservaNoVino     = "no_vino"
)

var EstadosReserva = []string{ReservaPendiente, ReservaConfirmada, ReservaSentada, ReservaCancelada, ReservaNoVino}

// Ocupan su mesa o salón: las que aún vienen y las que ya se sentaron.
var ReservasQueOcupan = []string{ReservaPendiente, ReservaConfirmada, ReservaSentada}

// Una reserva de mesa sin hora de fin ocupa su mesa este tiempo.
const MinutosReserva = 120

// Lo que pasa con el adelanto: entró y espera el cobro, se aplicó al cobro de su pedido, se le
// devolvió al cliente o el local se lo quedó (canceló o no vino).
const (
	AdelantoPendiente = "pendiente"
	AdelantoAplicado  = "aplicado"
	AdelantoDevuelto  = "devuelto"
	AdelantoRetenido  = "retenido"
)

type Reserva struct {
	ID          int64     `json:"id"`
	SucursalID  int64     `json:"sucursal_id"`
	MesaID      *int64    `json:"mesa_id"`
	AreaID      *int64    `json:"area_id"`
	CategoriaID *int64    `json:"categoria_id"`
	ClienteID   *int64    `json:"cliente_id"`
	UserID      *int64    `json:"user_id"`
	Nombre      string    `json:"nombre"`
	Telefono    *string   `json:"telefono"`
	Personas    int       `json:"personas"`
	Fecha       date.Date `json:"fecha"`
	Hora        string    `json:"hora"`
	HoraFin     *string   `json:"hora_fin"`
	Estado      string    `json:"estado"`
	Nota        *string   `json:"nota"`

	Adelanto                   numeric.Decimal `json:"adelanto"`
	AdelantoMetodo             *string         `json:"adelanto_metodo"`
	AdelantoMedioCobroID       *int64          `json:"adelanto_medio_cobro_id"`
	AdelantoOperacion          *string         `json:"adelanto_operacion"`
	AdelantoEstado             *string         `json:"adelanto_estado"`
	AdelantoCajaMovimientoID   *int64          `json:"adelanto_caja_movimiento_id"`
	AdelantoCuentaMovimientoID *int64          `json:"adelanto_cuenta_movimiento_id"`
	// El pedido a cuyo cobro se aplicó el adelanto.
	PedidoID  *int64    `json:"pedido_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Mesa      *Mesa             `json:"mesa,omitzero" model:"belongs_to"`
	Area      *Area             `json:"area,omitzero" model:"belongs_to"`
	Categoria *ReservaCategoria `json:"categoria,omitzero" model:"belongs_to,foreign_key=categoria_id"`
	User      *User             `json:"user,omitzero" model:"belongs_to"`
}

func (Reserva) TableName() string {
	return "reservas"
}

// Activa dice si la reserva aún cuenta: no fue cancelada, no faltó y no se sentó ya.
func (r Reserva) Activa() bool {
	return r.Estado == ReservaPendiente || r.Estado == ReservaConfirmada
}

// AdelantoPorAplicar dice si la reserva tiene un adelanto que aún no se aplicó, devolvió ni retuvo.
func (r Reserva) AdelantoPorAplicar() bool {
	return r.AdelantoEstado != nil && *r.AdelantoEstado == AdelantoPendiente
}

// Minutos pasa una hora "19:30" a minutos desde la medianoche.
func Minutos(hora string) int {
	if len(hora) != 5 {
		return 0
	}
	h, _ := strconv.Atoi(hora[:2])
	m, _ := strconv.Atoi(hora[3:])

	return h*60 + m
}

// HoraDe pasa minutos desde la medianoche a "19:30" (pasada la medianoche, vuelve a empezar).
func HoraDe(minutos int) string {
	minutos = ((minutos % 1440) + 1440) % 1440

	return fmt.Sprintf("%02d:%02d", minutos/60, minutos%60)
}

// Tramo es el inicio y fin de la reserva en minutos desde la medianoche de su fecha. Una hora de
// fin menor que la de inicio es del día siguiente (un salón de 20:00 a 01:00). Sin hora de fin,
// dura MinutosReserva.
func (r Reserva) Tramo() (int, int) {
	inicio := Minutos(r.Hora)
	if r.HoraFin == nil {
		return inicio, inicio + MinutosReserva
	}
	fin := Minutos(*r.HoraFin)
	if fin <= inicio {
		fin += 1440
	}

	return inicio, fin
}

// Se cruza dice si dos reservas del mismo día comparten algún minuto.
func (r Reserva) SeCruza(otra Reserva) bool {
	a1, a2 := r.Tramo()
	b1, b2 := otra.Tramo()

	return a1 < b2 && b1 < a2
}

// ReservaCategoria clasifica las reservas (cumpleaños, corporativo…); es de toda la empresa.
type ReservaCategoria struct {
	ID        int64     `json:"id"`
	Nombre    string    `json:"nombre"`
	Color     *string   `json:"color"`
	Activo    bool      `json:"activo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ReservaCategoria) TableName() string {
	return "reserva_categorias"
}
