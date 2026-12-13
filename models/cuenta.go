package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// TiposCuenta son los que se crean a mano; la bóveda de cada sucursal se crea sola al cerrar su caja.
var TiposCuenta = []string{"banco", "otro"}

// CuentaBoveda es donde queda el efectivo de una sucursal fuera de la caja.
const CuentaBoveda = "boveda"

// MetodosDigitales son los cobros que no quedan en la caja: caen en la cuenta de su medio de cobro.
var MetodosDigitales = []string{PagoYape, PagoPlin, PagoTarjeta, PagoTransferencia}

var nombresMetodo = map[string]string{
	PagoEfectivo: "efectivo", PagoYape: "Yape", PagoPlin: "Plin", PagoTarjeta: "POS", PagoTransferencia: "cuenta",
	PagoCredito: "crédito", PagoAdelantoReserva: "adelanto",
}

// NombreMetodo es el método como lo dice el cajero: Yape, Plin, POS.
func NombreMetodo(metodo string) string {
	if n, ok := nombresMetodo[metodo]; ok {
		return n
	}
	return metodo
}

const (
	CuentaIngreso = "ingreso"
	CuentaEgreso  = "egreso"

	OrigenManual        = "manual"
	OrigenTransferencia = "transferencia"
	OrigenDeposito      = "deposito"
	OrigenCompra        = "compra"
	OrigenGasto         = "gasto"
	OrigenVenta         = "venta"
	OrigenNota          = "nota"
	OrigenCobranza      = "cobranza"
	OrigenDetraccion    = "detraccion"
	OrigenCierre        = "cierre"
	OrigenApertura      = "apertura"
	OrigenReserva       = "reserva"

	MovimientoVigente = "vigente"
	MovimientoAnulado = "anulado"
)

// Cuenta es donde está la plata fuera de la caja: una cuenta de banco, la bóveda de una sucursal u
// otra. Yape, Plin y el POS no son cuentas: son medios de cobro que caen en una.
type Cuenta struct {
	ID           int64           `json:"id"`
	Nombre       string          `json:"nombre"`
	Tipo         string          `json:"tipo"`
	SucursalID   *int64          `json:"sucursal_id"`
	Banco        *string         `json:"banco"`
	Numero       *string         `json:"numero"`
	CCI          *string         `json:"cci" db:"cci"`
	Titular      *string         `json:"titular"`
	SaldoInicial numeric.Decimal `json:"saldo_inicial"`
	Activo       bool            `json:"activo"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Movimientos []CuentaMovimiento `json:"movimientos,omitzero" model:"has_many"`
}

func (Cuenta) TableName() string {
	return "cuentas"
}

func (c Cuenta) EsBoveda() bool {
	return c.Tipo == CuentaBoveda
}

// Saldo es el inicial más lo que entró menos lo que salió, sin lo anulado.
func (c Cuenta) Saldo(ctx context.Context) (numeric.Decimal, error) {
	suma := func(tipo string) (numeric.Decimal, error) {
		return model.Query[CuentaMovimiento]().
			WhereEq("cuenta_id", c.ID).WhereEq("tipo", tipo).WhereEq("estado", MovimientoVigente).
			Sum[numeric.Decimal](ctx, "monto")
	}
	entro, err := suma(CuentaIngreso)
	if err != nil {
		return entro, err
	}
	salio, err := suma(CuentaEgreso)
	if err != nil {
		return salio, err
	}

	return c.SaldoInicial.Add(entro).Sub(salio).Round(2), nil
}

type CuentaMovimiento struct {
	ID               int64           `json:"id"`
	CuentaID         int64           `json:"cuenta_id"`
	UserID           *int64          `json:"user_id"`
	Tipo             string          `json:"tipo"`
	Origen           string          `json:"origen"`
	Monto            numeric.Decimal `json:"monto"`
	Fecha            date.Date       `json:"fecha"`
	Concepto         string          `json:"concepto"`
	Operacion        *string         `json:"operacion"`
	ParejaID         *int64          `json:"pareja_id"`
	CajaMovimientoID *int64          `json:"caja_movimiento_id"`
	CajaID           *int64          `json:"caja_id"`
	PagoID           *int64          `json:"pago_id"`
	Estado           string          `json:"estado"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (CuentaMovimiento) TableName() string {
	return "cuenta_movimientos"
}

// MedioCobro es un Yape, Plin, POS o cuenta para transferencias de una sucursal (puede haber varios
// del mismo método): no tiene saldo, lo que se cobra por él entra a su cuenta.
type MedioCobro struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	Metodo     string    `json:"metodo"`
	Nombre     string    `json:"nombre"`
	CuentaID   int64     `json:"cuenta_id"`
	Activo     bool      `json:"activo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Cuenta   *Cuenta   `json:"cuenta,omitzero" model:"belongs_to"`
	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
}

func (MedioCobro) TableName() string {
	return "medios_cobro"
}
