package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	TomaEnCurso = "en_curso"
	TomaCerrada = "cerrada"
	TomaAnulada = "anulada"
)

// TomaInventario es un conteo físico del stock de una sucursal, de todos los insumos o de una
// categoría. Guarda el resumen de sus líneas para listarse sin leerlas: cuántas hay, cuántas se
// contaron y cuánto vale lo que falta y lo que sobra.
type TomaInventario struct {
	ID              int64           `json:"id"`
	SucursalID      int64           `json:"sucursal_id"`
	UserID          *int64          `json:"user_id"`
	Categoria       *string         `json:"categoria"`
	Fecha           date.Date       `json:"fecha"`
	Responsable     string          `json:"responsable"`
	Nota            *string         `json:"nota"`
	Estado          string          `json:"estado"`
	TotalLineas     int             `json:"total_lineas" db:",default"`
	Contadas        int             `json:"contadas" db:",default"`
	Faltante        numeric.Decimal `json:"faltante" db:",default"`
	Sobrante        numeric.Decimal `json:"sobrante" db:",default"`
	CerradaEn       *time.Time      `json:"cerrada_en"`
	AnuladaEn       *time.Time      `json:"anulada_en"`
	MotivoAnulacion *string         `json:"motivo_anulacion"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	User   *User       `json:"user,omitzero" model:"belongs_to"`
	Lineas []TomaLinea `json:"lineas,omitzero" model:"has_many,foreign_key=toma_inventario_id"`
}

func (TomaInventario) TableName() string {
	return "tomas_inventario"
}

// TomaLinea es un insumo de la toma: el stock del sistema y su costo al empezar, lo contado (nil si
// aún no se cuenta) y, al cerrar, el stock que había entonces y el ajuste que lo dejó en lo contado.
type TomaLinea struct {
	ID                     int64            `json:"id"`
	TomaInventarioID       int64            `json:"toma_inventario_id"`
	InsumoID               int64            `json:"insumo_id"`
	StockSistema           numeric.Decimal  `json:"stock_sistema"`
	Costo                  numeric.Decimal  `json:"costo"`
	CantidadContada        *numeric.Decimal `json:"cantidad_contada"`
	StockCierre            *numeric.Decimal `json:"stock_cierre"`
	Ajuste                 *numeric.Decimal `json:"ajuste"`
	InventarioMovimientoID *int64           `json:"inventario_movimiento_id"`
	CreatedAt              time.Time        `json:"created_at"`
	UpdatedAt              time.Time        `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (TomaLinea) TableName() string {
	return "toma_inventario_lineas"
}

// Diferencia es lo contado menos lo que decía el sistema: el ajuste aplicado si la toma ya se
// cerró, o contra el stock del inicio mientras se cuenta. Nil si no se contó.
func (l TomaLinea) Diferencia() *numeric.Decimal {
	if l.Ajuste != nil {
		return l.Ajuste
	}
	if l.CantidadContada == nil {
		return nil
	}
	d := l.CantidadContada.Sub(l.StockSistema).Round(3)

	return &d
}
