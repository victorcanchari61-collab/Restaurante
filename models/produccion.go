package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Preparado es un insumo que se produce (una salsa, una masa, porciones) con otros según su receta:
// los ingredientes de una tanda rinden Rendimiento unidades del preparado.
type Preparado struct {
	ID          int64           `json:"id"`
	InsumoID    int64           `json:"insumo_id"`
	Rendimiento numeric.Decimal `json:"rendimiento"`
	Nota        *string         `json:"nota"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Insumo       *Insumo                `json:"insumo,omitzero" model:"belongs_to"`
	Ingredientes []PreparadoIngrediente `json:"ingredientes,omitzero" model:"has_many"`
}

func (Preparado) TableName() string {
	return "preparados"
}

// PreparadoIngrediente es cuánto de un insumo lleva una tanda del preparado.
type PreparadoIngrediente struct {
	ID          int64           `json:"id"`
	PreparadoID int64           `json:"preparado_id"`
	InsumoID    int64           `json:"insumo_id"`
	Cantidad    numeric.Decimal `json:"cantidad"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (PreparadoIngrediente) TableName() string {
	return "preparado_ingredientes"
}

// Produccion es una orden de producción ya hecha en una sucursal: Cantidad es lo que se mandó a
// producir (de ahí sale cuánto de cada ingrediente se gastó), Merma lo que se perdió y Producido lo
// que entró al stock. El costo unitario es lo que costaron los ingredientes sobre lo producido.
type Produccion struct {
	ID            int64           `json:"id"`
	SucursalID    int64           `json:"sucursal_id"`
	InsumoID      int64           `json:"insumo_id"`
	UserID        *int64          `json:"user_id"`
	Rendimiento   numeric.Decimal `json:"rendimiento"`
	Cantidad      numeric.Decimal `json:"cantidad"`
	Merma         numeric.Decimal `json:"merma" db:",default"`
	Producido     numeric.Decimal `json:"producido"`
	CostoTotal    numeric.Decimal `json:"costo_total" db:",default"`
	CostoUnitario numeric.Decimal `json:"costo_unitario" db:",default"`
	VenceEn       *date.Date      `json:"vence_en"`
	Codigo        *string         `json:"codigo"`
	Nota          *string         `json:"nota"`
	LoteID        *int64          `json:"lote_id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	Insumo  *Insumo            `json:"insumo,omitzero" model:"belongs_to"`
	User    *User              `json:"user,omitzero" model:"belongs_to"`
	Insumos []ProduccionInsumo `json:"insumos,omitzero" model:"has_many"`
}

func (Produccion) TableName() string {
	return "producciones"
}

// ProduccionInsumo es lo que la producción gastó de un ingrediente y a qué costo por unidad.
type ProduccionInsumo struct {
	ID           int64           `json:"id"`
	ProduccionID int64           `json:"produccion_id"`
	InsumoID     int64           `json:"insumo_id"`
	Cantidad     numeric.Decimal `json:"cantidad"`
	Costo        numeric.Decimal `json:"costo" db:",default"`
	Subtotal     numeric.Decimal `json:"subtotal" db:",default"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (ProduccionInsumo) TableName() string {
	return "produccion_insumos"
}
