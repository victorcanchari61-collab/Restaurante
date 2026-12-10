package models

import "time"

// Estacion es donde se prepara un producto: cocina caliente, parrilla, bar…
// Cada sucursal tiene las suyas, como tiene su carta.
type Estacion struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	Nombre     string    `json:"nombre"`
	Activo     bool      `json:"activo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Productos      []Producto `json:"productos,omitzero" model:"has_many"`
	ProductosCount *int       `json:"productos_count,omitzero" model:"count"`
}

func (Estacion) TableName() string {
	return "estaciones"
}
