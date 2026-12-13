package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Por qué se perdió la mercadería.
const (
	MermaVencido     = "vencido"
	MermaMalEstado   = "mal_estado"
	MermaPreparacion = "preparacion_incorrecta"
	MermaDevolucion  = "devolucion_cliente"
	MermaAccidente   = "accidente"
	MermaOtro        = "otro"
)

var MotivosMerma = []string{MermaVencido, MermaMalEstado, MermaPreparacion, MermaDevolucion, MermaAccidente, MermaOtro}

// Merma es lo que una sucursal perdió: un insumo o un plato de la carta, que pierde lo que lleva su
// receta. Costo es lo que valía al costo de los lotes de donde salió.
type Merma struct {
	ID          int64           `json:"id"`
	SucursalID  int64           `json:"sucursal_id"`
	UserID      *int64          `json:"user_id"`
	InsumoID    *int64          `json:"insumo_id"`
	ProductoID  *int64          `json:"producto_id"`
	LoteID      *int64          `json:"lote_id"`
	Descripcion string          `json:"descripcion"`
	Unidad      string          `json:"unidad"`
	Cantidad    numeric.Decimal `json:"cantidad"`
	Motivo      string          `json:"motivo"`
	Nota        *string         `json:"nota"`
	Costo       numeric.Decimal `json:"costo" db:",default"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	User     *User       `json:"user,omitzero" model:"belongs_to"`
	Lote     *InsumoLote `json:"lote,omitzero" model:"belongs_to,foreign_key=lote_id"`
	Items    []MermaItem `json:"items,omitzero" model:"has_many"`
	Sucursal *Sucursal   `json:"sucursal,omitzero" model:"belongs_to"`
}

func (Merma) TableName() string {
	return "mermas"
}

// MermaItem es un insumo que salió del stock por la merma, con su movimiento en el kardex.
type MermaItem struct {
	ID           int64           `json:"id"`
	MermaID      int64           `json:"merma_id"`
	InsumoID     int64           `json:"insumo_id"`
	MovimientoID *int64          `json:"movimiento_id"`
	Cantidad     numeric.Decimal `json:"cantidad"`
	Costo        numeric.Decimal `json:"costo" db:",default"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (MermaItem) TableName() string {
	return "merma_items"
}
