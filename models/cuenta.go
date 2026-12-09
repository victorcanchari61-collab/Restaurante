package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

var TiposCuenta = []string{"banco", "otro"}

// MetodosDigitales son los cobros que no quedan en la caja: caen en la cuenta de su medio de cobro.
var MetodosDigitales = []string{PagoYape, PagoPlin, PagoTarjeta, PagoTransferencia}

var nombresMetodo = map[string]string{
	PagoEfectivo: "efectivo", PagoYape: "Yape", PagoPlin: "Plin", PagoTarjeta: "POS", PagoTransferencia: "cuenta",
	PagoCredito: "crédito",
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

	MovimientoVigente = "vigente"
	MovimientoAnulado = "anulado"
)

// Cuenta es donde está la plata fuera de la caja: una cuenta de banco (u otra, como una caja fuerte).
// Yape, Plin y el POS no son cuentas: son medios de cobro que caen en una.
type Cuenta struct {
	ID           int64           `json:"id"`
	Nombre       string          `json:"nombre"`
	Tipo         string          `json:"tipo"`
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
