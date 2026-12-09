package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	GastoRegistrado = "registrado"
	GastoAnulado    = "anulado"
)

var CategoriasGasto = []string{
	"servicios", "alquiler", "sueldos", "mantenimiento", "impuestos", "marketing", "transporte", "limpieza", "otro",
}

type Gasto struct {
	ID               int64           `json:"id"`
	SucursalID       int64           `json:"sucursal_id"`
	UserID           *int64          `json:"user_id"`
	ProveedorID      *int64          `json:"proveedor_id"`
	Categoria        string          `json:"categoria"`
	Concepto         string          `json:"concepto"`
	Monto            numeric.Decimal `json:"monto"`
	Fecha            date.Date       `json:"fecha"`
	Metodo           string          `json:"metodo"`
	TipoDoc          string          `json:"tipo_doc"`
	Numero           *string         `json:"numero"`
	CajaMovimientoID *int64          `json:"caja_movimiento_id"`
	// La salida de un banco o billetera, si se pagó desde una cuenta.
	CuentaMovimientoID *int64     `json:"cuenta_movimiento_id"`
	Estado             string     `json:"estado"`
	AnuladoEn          *time.Time `json:"anulado_en"`
	MotivoAnulacion    *string    `json:"motivo_anulacion"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Proveedor *Proveedor `json:"proveedor,omitzero" model:"belongs_to"`
	User      *User      `json:"user,omitzero" model:"belongs_to"`
}

func (Gasto) TableName() string {
	return "gastos"
}
