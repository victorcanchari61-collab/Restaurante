package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

const (
	CajaAbierta = "abierta"
	CajaCerrada = "cerrada"

	MovimientoIngreso = "ingreso"
	MovimientoEgreso  = "egreso"

	PagoEfectivo      = "efectivo"
	PagoTarjeta       = "tarjeta"
	PagoYape          = "yape"
	PagoPlin          = "plin"
	PagoTransferencia = "transferencia"
	// PagoMixto marca un gasto o pago al personal que se pagó en partes con distintos métodos.
	PagoMixto = "mixto"
	// PagoCredito es la parte de una cuenta que el cliente queda debiendo: no entra a la caja.
	PagoCredito = "credito"
	// PagoAdelantoReserva es lo que el cliente pagó antes, al reservar: se aplica al cobro de su pedido y
	// no entra otra vez a la caja (ya entró al recibirlo).
	PagoAdelantoReserva = "adelanto"
)

var MetodosPago = []string{PagoEfectivo, PagoTarjeta, PagoYape, PagoPlin, PagoTransferencia}

// MetodosCobro son con los que se cobra una cuenta: los de siempre y el crédito al cliente.
var MetodosCobro = []string{PagoEfectivo, PagoTarjeta, PagoYape, PagoPlin, PagoTransferencia, PagoCredito}

// Denominaciones son los billetes y monedas en soles que se cuentan en el arqueo, de mayor a menor.
var Denominaciones = []string{"200", "100", "50", "20", "10", "5", "2", "1", "0.50", "0.20", "0.10"}

// Conteo es cuántos billetes o monedas de una denominación hay en el cajón.
type Conteo struct {
	Denominacion numeric.Decimal `json:"denominacion"`
	Cantidad     int             `json:"cantidad"`
}

// Caja es un turno de cobro de una sucursal: una sola abierta a la vez. Se abre con el fondo que dejó
// el cierre anterior (más lo que se trae de la bóveda) y al cerrar lo contado se reparte entre el
// fondo para el siguiente turno y la bóveda.
type Caja struct {
	ID             int64              `json:"id"`
	SucursalID     int64              `json:"sucursal_id"`
	UserID         int64              `json:"user_id"`
	CerradaPor     *int64             `json:"cerrada_por"`
	Estado         string             `json:"estado"`
	MontoInicial   numeric.Decimal    `json:"monto_inicial"`
	DesdeBoveda    numeric.Decimal    `json:"desde_boveda"`
	NotaApertura   *string            `json:"nota_apertura"`
	MontoEsperado  *numeric.Decimal   `json:"monto_esperado"`
	MontoContado   *numeric.Decimal   `json:"monto_contado"`
	Arqueo         *db.JSON[[]Conteo] `json:"arqueo"`
	FondoSiguiente *numeric.Decimal   `json:"fondo_siguiente"`
	Nota           *string            `json:"nota"`
	CerradaEn      *time.Time         `json:"cerrada_en"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Cerrador *User     `json:"cerrador,omitzero" model:"belongs_to,foreign_key=cerrada_por"`
	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
}

// Diferencia es lo contado menos lo esperado al cerrar (negativa si faltó); nil si sigue abierta.
func (c Caja) Diferencia() *numeric.Decimal {
	if c.MontoContado == nil || c.MontoEsperado == nil {
		return nil
	}
	d := c.MontoContado.Sub(*c.MontoEsperado)

	return &d
}

// ABoveda es lo que el cierre mandó a la bóveda: lo contado menos el fondo que quedó; nil si sigue abierta.
func (c Caja) ABoveda() *numeric.Decimal {
	if c.MontoContado == nil || c.FondoSiguiente == nil {
		return nil
	}
	a := c.MontoContado.Sub(*c.FondoSiguiente)

	return &a
}

func (Caja) TableName() string {
	return "cajas"
}

type CajaMovimiento struct {
	ID        int64           `json:"id"`
	CajaID    int64           `json:"caja_id"`
	UserID    int64           `json:"user_id"`
	Tipo      string          `json:"tipo"`
	Monto     numeric.Decimal `json:"monto"`
	Concepto  string          `json:"concepto"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (CajaMovimiento) TableName() string {
	return "caja_movimientos"
}

type Pago struct {
	ID       int64  `json:"id"`
	PedidoID int64  `json:"pedido_id"`
	CajaID   int64  `json:"caja_id"`
	UserID   int64  `json:"user_id"`
	Metodo   string `json:"metodo"`
	// El Yape, Plin o POS por el que entró, si el método tiene medio de cobro.
	MedioCobroID *int64           `json:"medio_cobro_id"`
	Monto        numeric.Decimal  `json:"monto"`
	Recibido     *numeric.Decimal `json:"recibido"`
	Vuelto       numeric.Decimal  `json:"vuelto"`
	Operacion    *string          `json:"operacion"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`

	Pedido *Pedido `json:"pedido,omitzero" model:"belongs_to"`
}

func (Pago) TableName() string {
	return "pagos"
}
