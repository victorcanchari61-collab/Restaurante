package models

import "time"

type Categoria struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	Nombre     string    `json:"nombre"`
	Orden      int       `json:"orden"`
	Activo     bool      `json:"activo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Productos      []Producto `json:"productos,omitzero" model:"has_many"`
	ProductosCount *int       `json:"productos_count,omitzero" model:"count"`
}

func (Categoria) TableName() string {
	return "categorias"
}
