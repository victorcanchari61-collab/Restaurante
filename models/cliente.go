package models

import "time"

var DocsCliente = []string{"dni", "ruc", "ce", "otro"}

type Cliente struct {
	ID         int64     `json:"id"`
	TipoDoc    string    `json:"tipo_doc"`
	NumDoc     *string   `json:"num_doc"`
	Nombre     string    `json:"nombre"`
	Telefono   *string   `json:"telefono"`
	Email      *string   `json:"email"`
	Direccion  *string   `json:"direccion"`
	Referencia *string   `json:"referencia"`
	Nota       *string   `json:"nota"`
	Puntos     int       `json:"puntos"`
	Activo     bool      `json:"activo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	PedidosCount *int     `json:"pedidos_count,omitzero" model:"count"`
	Pedidos      []Pedido `json:"pedidos,omitzero" model:"has_many"`
}

func (Cliente) TableName() string {
	return "clientes"
}
