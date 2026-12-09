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
	Estado             string     `json:"estado"`
	AnuladoEn          *time.Time `json:"anulado_en"`
	MotivoAnulacion    *string    `json:"motivo_anulacion"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	Proveedor *Proveedor  `json:"proveedor,omitzero" model:"belongs_to"`
	User      *User       `json:"user,omitzero" model:"belongs_to"`
	Pagos     []GastoPago `json:"pagos,omitzero" model:"has_many"`
}

func (Gasto) TableName() string {
	return "gastos"
}

// GastoPago es una parte de lo que se pagó del gasto: con qué método y de dónde salió (la caja,
// una cuenta, o ninguna de las dos si solo se anotó).
type GastoPago struct {
	ID                 int64           `json:"id"`
	GastoID            int64           `json:"gasto_id"`
	Metodo             string          `json:"metodo"`
	Monto              numeric.Decimal `json:"monto"`
	CajaMovimientoID   *int64          `json:"caja_movimiento_id"`
	CuentaMovimientoID *int64          `json:"cuenta_movimiento_id"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

func (GastoPago) TableName() string {
	return "gasto_pagos"
}
