package models

import (
	"context"
	"time"

	"go.laravel.com/numeric"
)

type Sucursal struct {
	ID        int64  `json:"id"`
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"`
	// Para las guías de remisión: el ubigeo del local y su código de establecimiento anexo en SUNAT.
	Ubigeo                *string         `json:"ubigeo"`
	CodigoEstablecimiento *string         `json:"codigo_establecimiento"`
	Telefono              *string         `json:"telefono"`
	Horarios              *string         `json:"horarios"`
	Impuesto              numeric.Decimal `json:"impuesto"`
	// Hasta qué porcentaje del precio sin IGV puede costar la receta de un plato.
	FoodCostObjetivo numeric.Decimal `json:"food_cost_objetivo" db:",default"`
	// El token de la carta QR general (solo ver la carta, sin mesa) y si la carta recibe pedidos.
	CartaToken   *string   `json:"-"`
	CartaPedidos bool      `json:"carta_pedidos" db:",default"`
	Activo       bool      `json:"activo"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Users      []User `json:"users,omitzero" model:"has_many"`
	UsersCount *int   `json:"users_count,omitzero" model:"count"`
	Areas      []Area `json:"areas,omitzero" model:"has_many"`
}

func (Sucursal) TableName() string {
	return "sucursales"
}

// Creating le da a cada sucursal nueva el token de su carta QR general.
func (s *Sucursal) Creating(context.Context) error {
	if s.CartaToken == nil {
		s.CartaToken = new(NuevoTokenQR())
	}

	return nil
}
