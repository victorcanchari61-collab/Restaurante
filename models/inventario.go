package models

import (
	"time"

	"go.laravel.com/numeric"
)

const (
	MovEntrada = "entrada"
	MovSalida  = "salida"
	MovAjuste  = "ajuste"
	MovVenta   = "venta"
)

// Para qué es el insumo. Los de cocina, bebidas y bar suelen gastarse por receta al vender;
// los de limpieza y descartables salen a mano, como consumo interno.
var CategoriasInsumo = []string{"cocina", "bebida", "bar", "limpieza", "descartable", "otro"}

// Unidades en que se cuenta un insumo; la receta usa la misma.
var Unidades = []string{"kg", "g", "l", "ml", "und"}

type Insumo struct {
	ID          int64           `json:"id"`
	Nombre      string          `json:"nombre"`
	Categoria   string          `json:"categoria"`
	Unidad      string          `json:"unidad"`
	Costo       numeric.Decimal `json:"costo"`
	StockMinimo numeric.Decimal `json:"stock_minimo"`
	Activo      bool            `json:"activo"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	RecetasCount *int `json:"recetas_count,omitzero" model:"count"`

	Recetas []Receta `json:"recetas,omitzero" model:"has_many"`
}

func (Insumo) TableName() string {
	return "insumos"
}

type InsumoStock struct {
	ID         int64           `json:"id"`
	InsumoID   int64           `json:"insumo_id"`
	SucursalID int64           `json:"sucursal_id"`
	Cantidad   numeric.Decimal `json:"cantidad"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func (InsumoStock) TableName() string {
	return "insumo_stocks"
}

type Receta struct {
	ID         int64           `json:"id"`
	ProductoID int64           `json:"producto_id"`
	InsumoID   int64           `json:"insumo_id"`
	Cantidad   numeric.Decimal `json:"cantidad"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (Receta) TableName() string {
	return "recetas"
}

type InventarioMovimiento struct {
	ID         int64           `json:"id"`
	SucursalID int64           `json:"sucursal_id"`
	InsumoID   int64           `json:"insumo_id"`
	UserID     *int64          `json:"user_id"`
	PedidoID   *int64          `json:"pedido_id"`
	Tipo       string          `json:"tipo"`
	Cantidad   numeric.Decimal `json:"cantidad"`
	Saldo      numeric.Decimal `json:"saldo"`
	Motivo     *string         `json:"motivo"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
	User   *User   `json:"user,omitzero" model:"belongs_to"`
}

func (InventarioMovimiento) TableName() string {
	return "inventario_movimientos"
}
