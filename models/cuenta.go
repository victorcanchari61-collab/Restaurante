package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

var TiposCuenta = []string{"banco", "billetera", "otro"}

const (
	CuentaIngreso = "ingreso"
	CuentaEgreso  = "egreso"

	OrigenManual        = "manual"
	OrigenTransferencia = "transferencia"
	OrigenDeposito      = "deposito"
	OrigenCompra        = "compra"
	OrigenGasto         = "gasto"

	MovimientoVigente = "vigente"
	MovimientoAnulado = "anulado"
)

// Cuenta es un lugar donde está la plata fuera de la caja: una cuenta de banco, Yape, Plin.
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
	ParejaID         *int64          `json:"pareja_id"`
	CajaMovimientoID *int64          `json:"caja_movimiento_id"`
	Estado           string          `json:"estado"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (CuentaMovimiento) TableName() string {
	return "cuenta_movimientos"
}
