package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Producto struct {
	ID          int64           `json:"id"`
	SucursalID  int64           `json:"sucursal_id"`
	CategoriaID int64           `json:"categoria_id"`
	EstacionID  *int64          `json:"estacion_id"`
	Nombre      string          `json:"nombre"`
	Descripcion *string         `json:"descripcion"`
	Precio      numeric.Decimal `json:"precio"`
	Activo      bool            `json:"activo"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Categoria *Categoria `json:"categoria,omitzero" model:"belongs_to"`
	Estacion  *Estacion  `json:"estacion,omitzero" model:"belongs_to"`
	Recetas   []Receta   `json:"recetas,omitzero" model:"has_many"`
}

func (Producto) TableName() string {
	return "productos"
}
