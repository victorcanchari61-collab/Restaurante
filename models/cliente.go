package models

import (
	"time"

	"go.laravel.com/numeric"
)

var DocsCliente = []string{"dni", "ruc", "ce", "otro"}

type Cliente struct {
	ID         int64   `json:"id"`
	TipoDoc    string  `json:"tipo_doc"`
	NumDoc     *string `json:"num_doc"`
	Nombre     string  `json:"nombre"`
	Telefono   *string `json:"telefono"`
	Email      *string `json:"email"`
	Direccion  *string `json:"direccion"`
	Referencia *string `json:"referencia"`
	Nota       *string `json:"nota"`
	Puntos     int     `json:"puntos"`
	// Sin límite (o en 0) no se le vende al crédito.
	LimiteCredito *numeric.Decimal `json:"limite_credito"`
	DiasCredito   int              `json:"dias_credito"`
	Activo        bool             `json:"activo"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`

	PedidosCount *int     `json:"pedidos_count,omitzero" model:"count"`
	Pedidos      []Pedido `json:"pedidos,omitzero" model:"has_many"`
}

func (Cliente) TableName() string {
	return "clientes"
}

// DaCredito dice si al cliente se le puede vender al crédito.
func (c Cliente) DaCredito() bool {
	return c.Activo && c.LimiteCredito != nil && c.LimiteCredito.Sign() > 0
}
