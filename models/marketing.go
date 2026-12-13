package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Una promoción descuenta un porcentaje a todo, a una categoría o a un producto.
const (
	AlcanceTodo      = "todo"
	AlcanceCategoria = "categoria"
	AlcanceProducto  = "producto"
)

var AlcancesPromocion = []string{AlcanceTodo, AlcanceCategoria, AlcanceProducto}

// Tipos de promoción: un porcentaje del plato, un precio fijo (los extras se cobran aparte) o 2x1.
const (
	PromocionPorcentaje = "porcentaje"
	PromocionPrecioFijo = "precio_fijo"
	PromocionDosPorUno  = "dos_por_uno"
)

var TiposPromocion = []string{PromocionPorcentaje, PromocionPrecioFijo, PromocionDosPorUno}

// Promocion (happy hour) rebaja sola los platos pedidos dentro de sus días, horas y fechas, por
// los canales elegidos (vacío, todos).
type Promocion struct {
	ID          int64            `json:"id"`
	SucursalID  *int64           `json:"sucursal_id"`
	Nombre      string           `json:"nombre"`
	Tipo        string           `json:"tipo" db:",default"`
	Porcentaje  numeric.Decimal  `json:"porcentaje"`
	Precio      *numeric.Decimal `json:"precio"`
	Alcance     string           `json:"alcance"`
	Canales     *string          `json:"canales"`
	CategoriaID *int64           `json:"categoria_id"`
	ProductoID  *int64           `json:"producto_id"`
	Dias        *string          `json:"dias"`
	HoraDesde   *string          `json:"hora_desde"`
	HoraHasta   *string          `json:"hora_hasta"`
	Desde       *date.Date       `json:"desde"`
	Hasta       *date.Date       `json:"hasta"`
	Activo      bool             `json:"activo"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

func (Promocion) TableName() string {
	return "promociones"
}

// Un cupón descuenta un porcentaje o un monto fijo de la cuenta.
const (
	CuponPorcentaje = "porcentaje"
	CuponMonto      = "monto"
)

var TiposCupon = []string{CuponPorcentaje, CuponMonto}

type Cupon struct {
	ID          int64           `json:"id"`
	Codigo      string          `json:"codigo"`
	Descripcion *string         `json:"descripcion"`
	Tipo        string          `json:"tipo"`
	Valor       numeric.Decimal `json:"valor"`
	Minimo      numeric.Decimal `json:"minimo"`
	UsosMax     *int            `json:"usos_max"`
	Usos        int             `json:"usos"`
	Desde       *date.Date      `json:"desde"`
	Hasta       *date.Date      `json:"hasta"`
	Activo      bool            `json:"activo"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	// Las sucursales donde vale el cupón.
	Sucursales []Sucursal `json:"sucursales,omitzero" model:"belongs_to_many"`
}

func (Cupon) TableName() string {
	return "cupones"
}

// ProgramaPuntos es la única configuración de puntos: cuánto hay que gastar para ganar un punto
// y cuánto vale un punto al canjearlo.
type ProgramaPuntos struct {
	ID            int64           `json:"id"`
	Activo        bool            `json:"activo"`
	SolesPorPunto numeric.Decimal `json:"soles_por_punto"`
	ValorPunto    numeric.Decimal `json:"valor_punto"`
	MinimoCanje   int             `json:"minimo_canje"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (ProgramaPuntos) TableName() string {
	return "programa_puntos"
}

const (
	PuntosGanados   = "ganado"
	PuntosCanjeados = "canjeado"
	PuntosAjuste    = "ajuste"
)

type PuntoMovimiento struct {
	ID        int64     `json:"id"`
	ClienteID int64     `json:"cliente_id"`
	PedidoID  *int64    `json:"pedido_id"`
	UserID    *int64    `json:"user_id"`
	Tipo      string    `json:"tipo"`
	Puntos    int       `json:"puntos"`
	Nota      *string   `json:"nota"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Cliente *Cliente `json:"cliente,omitzero" model:"belongs_to"`
	User    *User    `json:"user,omitzero" model:"belongs_to"`
}

func (PuntoMovimiento) TableName() string {
	return "punto_movimientos"
}
