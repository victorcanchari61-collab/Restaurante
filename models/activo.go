package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	ActivoBueno     = "bueno"
	ActivoRegular   = "regular"
	ActivoMalogrado = "malogrado"
	ActivoBaja      = "baja"

	ActivoMovAlta     = "alta"
	ActivoMovCambio   = "cambio"
	ActivoMovTraslado = "traslado"
	ActivoMovBaja     = "baja"
	// Un mantenimiento hecho (preventivo o correctivo).
	ActivoMovMantenimiento = "mantenimiento"
)

var (
	CategoriasActivo = []string{"mobiliario", "cocina", "menaje", "electronica", "decoracion", "otro"}
	// Los estados que se eligen a mano; la baja tiene su propio paso.
	EstadosActivo = []string{ActivoBueno, ActivoRegular, ActivoMalogrado}
)

type Activo struct {
	ID                  int64            `json:"id"`
	SucursalID          int64            `json:"sucursal_id"`
	AreaID              *int64           `json:"area_id"`
	Codigo              string           `json:"codigo"`
	Nombre              string           `json:"nombre"`
	Categoria           string           `json:"categoria"`
	Marca               *string          `json:"marca"`
	Modelo              *string          `json:"modelo"`
	Serie               *string          `json:"serie"`
	Cantidad            int              `json:"cantidad"`
	Estado              string           `json:"estado"`
	Costo               *numeric.Decimal `json:"costo"`
	CompradoEn          *date.Date       `json:"comprado_en"`
	ResponsableID       *int64           `json:"responsable_id"`
	RequerimientoItemID *int64           `json:"requerimiento_item_id"`
	Nota                *string          `json:"nota"`
	BajaEn              *time.Time       `json:"baja_en"`
	MotivoBaja          *string          `json:"motivo_baja"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`

	Area        *Area               `json:"area,omitzero" model:"belongs_to"`
	Responsable *User               `json:"responsable,omitzero" model:"belongs_to,foreign_key=responsable_id"`
	Movimientos []ActivoMovimiento  `json:"movimientos,omitzero" model:"has_many"`
	Planes      []MantenimientoPlan `json:"planes,omitzero" model:"has_many"`
}

func (Activo) TableName() string {
	return "activos"
}

type ActivoMovimiento struct {
	ID        int64     `json:"id"`
	ActivoID  int64     `json:"activo_id"`
	UserID    *int64    `json:"user_id"`
	Tipo      string    `json:"tipo"`
	Detalle   string    `json:"detalle"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (ActivoMovimiento) TableName() string {
	return "activo_movimientos"
}
