package models

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/numeric"
)

type Producto struct {
	ID          int64           `json:"id"`
	SucursalID  int64           `json:"sucursal_id"`
	CategoriaID int64           `json:"categoria_id"`
	EstacionID  *int64          `json:"estacion_id"`
	Tipo        string          `json:"tipo" db:",default"`
	Nombre      string          `json:"nombre"`
	Descripcion *string         `json:"descripcion"`
	Precio      numeric.Decimal `json:"precio"`
	// Precio en otros canales; vacío es el mismo del salón. Ver PrecioEn.
	PrecioLlevar   *numeric.Decimal `json:"precio_llevar"`
	PrecioDelivery *numeric.Decimal `json:"precio_delivery"`
	PrecioQr       *numeric.Decimal `json:"precio_qr"`
	Activo         bool             `json:"activo"`
	// Cuándo se vende (el menú del día): días "1,2,3" (1 es lunes) y horas "HH:MM"; vacío es siempre.
	Dias      *string   `json:"dias"`
	HoraDesde *string   `json:"hora_desde"`
	HoraHasta *string   `json:"hora_hasta"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Categoria *Categoria `json:"categoria,omitzero" model:"belongs_to"`
	Estacion  *Estacion  `json:"estacion,omitzero" model:"belongs_to"`
	Recetas   []Receta   `json:"recetas,omitzero" model:"has_many"`

	Modificadores []ModificadorGrupo `json:"modificadores,omitzero" model:"belongs_to_many"`
	Componentes   []ComboComponente  `json:"componentes,omitzero" model:"has_many,foreign_key=combo_id"`
}

func (Producto) TableName() string {
	return "productos"
}

func (p Producto) EsCombo() bool {
	return p.Tipo == ProductoCombo
}

// Disponible dice si el producto se vende en ese momento (hora de Lima), según sus días y horas.
func (p Producto) Disponible(cuando time.Time) bool {
	t := cuando.In(Lima)
	if p.Dias != nil && *p.Dias != "" {
		hoy := strconv.Itoa((int(t.Weekday())+6)%7 + 1)
		if !slices.Contains(strings.Split(*p.Dias, ","), hoy) {
			return false
		}
	}

	return EnHorario(p.HoraDesde, p.HoraHasta, t.Format("15:04"))
}
