package models

import (
	"strings"
	"time"

	"go.laravel.com/numeric"
)

// ModificadorGrupo es un grupo de opciones de la carta de una sucursal que se elige al pedir un
// plato: "Término de la carne" (obligatorio, elige 1), "Adicionales" (hasta 3, con precio extra).
// Obligatorio pide al menos una opción (y al menos el mínimo); si no lo es, se puede no elegir nada,
// pero si se elige algo vale el mínimo. Nunca más del máximo.
type ModificadorGrupo struct {
	ID          int64     `json:"id"`
	SucursalID  int64     `json:"sucursal_id"`
	Nombre      string    `json:"nombre"`
	Minimo      int       `json:"minimo"`
	Maximo      int       `json:"maximo"`
	Obligatorio bool      `json:"obligatorio"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Opciones       []ModificadorOpcion `json:"opciones,omitzero" model:"has_many"`
	Productos      []Producto          `json:"productos,omitzero" model:"belongs_to_many"`
	ProductosCount *int                `json:"productos_count,omitzero" model:"count"`
}

func (ModificadorGrupo) TableName() string {
	return "modificador_grupos"
}

// MinimoAElegir es cuántas opciones hay que elegir como mínimo si se elige alguna (o siempre, si es obligatorio).
func (g ModificadorGrupo) MinimoAElegir() int {
	if g.Obligatorio {
		return max(g.Minimo, 1)
	}

	return g.Minimo
}

// ModificadorOpcion es una opción de un grupo, con lo que suma al precio (puede ser 0) y, si gasta
// un insumo (el queso extra), cuánto se descuenta del stock por porción.
type ModificadorOpcion struct {
	ID                 int64            `json:"id"`
	ModificadorGrupoID int64            `json:"modificador_grupo_id"`
	Nombre             string           `json:"nombre"`
	Precio             numeric.Decimal  `json:"precio"`
	InsumoID           *int64           `json:"insumo_id"`
	Cantidad           *numeric.Decimal `json:"cantidad"`
	Activo             bool             `json:"activo"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (ModificadorOpcion) TableName() string {
	return "modificador_opciones"
}

const (
	ProductoSimple = "simple"
	ProductoCombo  = "combo"
)

// ComboComponente es un plato que lleva un combo. Los componentes con el mismo grupo son una
// elección ("Entrada": se elige uno); un grupo con un solo plato es fijo. Extra es lo que suma al
// precio del combo elegir ese plato.
type ComboComponente struct {
	ID         int64           `json:"id"`
	ComboID    int64           `json:"combo_id"`
	Grupo      string          `json:"grupo"`
	Orden      int             `json:"orden"`
	ProductoID int64           `json:"producto_id"`
	Extra      numeric.Decimal `json:"extra"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	Producto *Producto `json:"producto,omitzero" model:"belongs_to"`
}

func (ComboComponente) TableName() string {
	return "combo_componentes"
}

// Eleccion es la copia de lo que se eligió en un plato pedido: una opción de un modificador o, en un
// combo, el plato de uno de sus grupos. Guarda nombre y precio de ese momento.
type Eleccion struct {
	OpcionID     *int64          `json:"opcion_id,omitempty"`
	ComponenteID *int64          `json:"componente_id,omitempty"`
	ProductoID   *int64          `json:"producto_id,omitempty"`
	Grupo        string          `json:"grupo"`
	Nombre       string          `json:"nombre"`
	Precio       numeric.Decimal `json:"precio"`
}

// Etiqueta es cómo se lee la elección junto al plato: lo que se cobra aparte va con "+".
func (e Eleccion) Etiqueta() string {
	if e.OpcionID != nil && e.Precio.Sign() > 0 {
		return "+" + e.Nombre
	}

	return e.Nombre
}

// Describir es el nombre del plato con lo elegido: "Lomo saltado (3/4, +Queso)".
func Describir(nombre string, elecciones []Eleccion) string {
	if len(elecciones) == 0 {
		return nombre
	}

	partes := make([]string, len(elecciones))
	for i, e := range elecciones {
		partes[i] = e.Etiqueta()
	}

	return nombre + " (" + strings.Join(partes, ", ") + ")"
}
