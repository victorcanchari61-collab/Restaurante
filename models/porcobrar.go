package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	PorCobrarPendiente = "pendiente"
	PorCobrarPagada    = "pagada"
	PorCobrarAnulada   = "anulada"

	AbonoVigente = "vigente"
	AbonoAnulado = "anulado"
)

// CuentaPorCobrar es lo que un cliente quedó debiendo de una venta al crédito.
type CuentaPorCobrar struct {
	ID              int64           `json:"id"`
	SucursalID      int64           `json:"sucursal_id"`
	ClienteID       int64           `json:"cliente_id"`
	PedidoID        *int64          `json:"pedido_id"`
	ComprobanteID   *int64          `json:"comprobante_id"`
	UserID          *int64          `json:"user_id"`
	Fecha           date.Date       `json:"fecha"`
	VenceEn         date.Date       `json:"vence_en"`
	Monto           numeric.Decimal `json:"monto"`
	Abonado         numeric.Decimal `json:"abonado"`
	Estado          string          `json:"estado"`
	AnuladaEn       *time.Time      `json:"anulada_en"`
	MotivoAnulacion *string         `json:"motivo_anulacion"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Cliente     *Cliente     `json:"cliente,omitzero" model:"belongs_to"`
	Comprobante *Comprobante `json:"comprobante,omitzero" model:"belongs_to"`
	Abonos      []Abono      `json:"abonos,omitzero" model:"has_many"`
}

func (CuentaPorCobrar) TableName() string {
	return "cuentas_por_cobrar"
}

// Saldo es lo que falta cobrar; nada si está anulada.
func (c CuentaPorCobrar) Saldo() numeric.Decimal {
	if c.Estado == PorCobrarAnulada {
		return numeric.Decimal{}
	}

	return c.Monto.Sub(c.Abonado).Round(2)
}

// Abono es un pago del cliente a cuenta de lo que debe: entra a la caja (efectivo) o a una cuenta.
type Abono struct {
	ID                 int64           `json:"id"`
	CuentaPorCobrarID  int64           `json:"cuenta_por_cobrar_id"`
	UserID             *int64          `json:"user_id"`
	Metodo             string          `json:"metodo"`
	Monto              numeric.Decimal `json:"monto"`
	CajaMovimientoID   *int64          `json:"caja_movimiento_id"`
	CuentaMovimientoID *int64          `json:"cuenta_movimiento_id"`
	Nota               *string         `json:"nota"`
	Estado             string          `json:"estado"`
	AnuladoEn          *time.Time      `json:"anulado_en"`
	MotivoAnulacion    *string         `json:"motivo_anulacion"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`

	User            *User            `json:"user,omitzero" model:"belongs_to"`
	CuentaPorCobrar *CuentaPorCobrar `json:"cuenta_por_cobrar,omitzero" model:"belongs_to"`
}

func (Abono) TableName() string {
	return "abonos"
}
