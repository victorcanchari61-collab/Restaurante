package models

import "time"

// Estacion es donde se prepara un producto: cocina caliente, parrilla, bar…
// Es común a todas las sucursales; la cocina de cada sucursal ve sus propios pedidos por estación.
type Estacion struct {
	ID        int64     `json:"id"`
	Nombre    string    `json:"nombre"`
	Activo    bool      `json:"activo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Productos      []Producto `json:"productos,omitzero" model:"has_many"`
	ProductosCount *int       `json:"productos_count,omitzero" model:"count"`
}

func (Estacion) TableName() string {
	return "estaciones"
}
