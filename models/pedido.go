package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

const (
	PedidoAbierto   = "abierto"
	PedidoPorCobrar = "por_cobrar"
	PedidoPagado    = "pagado"
	PedidoAnulado   = "anulado"

	PedidoEnMesa     = "mesa"
	PedidoParaLlevar = "llevar"
	PedidoDelivery   = "delivery"
)

// Pedido es la cuenta de una mesa: se abre al sentar a los clientes y recibe una o más rondas de platos.
type Pedido struct {
	ID         int64           `json:"id"`
	SucursalID int64           `json:"sucursal_id"`
	MesaID     *int64          `json:"mesa_id"`
	UserID     int64           `json:"user_id"`
	Tipo       string          `json:"tipo"`
	Estado     string          `json:"estado"`
	Personas   int             `json:"personas"`
	Ninos      int             `json:"ninos"`
	Total      numeric.Decimal `json:"total"`
	Rondas     int             `json:"rondas"`
	CajaID     *int64          `json:"caja_id"`
	Descuento  numeric.Decimal `json:"descuento"`
	// De dónde salió el descuento, además de lo que la caja descuenta a mano.
	PromocionDescuento numeric.Decimal `json:"promocion_descuento"`
	CuponID            *int64          `json:"cupon_id"`
	CuponDescuento     numeric.Decimal `json:"cupon_descuento"`
	PuntosCanjeados    int             `json:"puntos_canjeados"`
	PuntosGanados      int             `json:"puntos_ganados"`
	Propina            numeric.Decimal `json:"propina"`
	CobradoEn          *time.Time      `json:"cobrado_en"`
	// Solo para llevar y delivery.
	ClienteID     *int64  `json:"cliente_id"`
	ClienteNombre *string `json:"cliente_nombre"`
	Telefono      *string `json:"telefono"`
	Direccion     *string `json:"direccion"`
	// Solo delivery.
	ZonaID       *int64          `json:"zona_id"`
	Envio        numeric.Decimal `json:"envio"`
	RepartidorID *int64          `json:"repartidor_id"`
	Reparto      *string         `json:"reparto"`
	SalioEn      *time.Time      `json:"salio_en"`
	EntregadoEn  *time.Time      `json:"entregado_en"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Mesa       *Mesa        `json:"mesa,omitzero" model:"belongs_to"`
	Zona       *Zona        `json:"zona,omitzero" model:"belongs_to"`
	Repartidor *Empleado    `json:"repartidor,omitzero" model:"belongs_to"`
	User       *User        `json:"user,omitzero" model:"belongs_to"`
	Items      []PedidoItem `json:"items,omitzero" model:"has_many"`
	ItemsCount *int         `json:"items_count,omitzero" model:"count"`
	Pagos      []Pago       `json:"pagos,omitzero" model:"has_many"`

	Comprobantes []Comprobante `json:"comprobantes,omitzero" model:"has_many"`
}

// PorPagar es lo que se cobra: el total de los platos, menos el descuento, más el envío y la propina.
func (p Pedido) PorPagar() numeric.Decimal {
	return p.Total.Sub(p.Descuento).Add(p.Envio).Add(p.Propina)
}

func (Pedido) TableName() string {
	return "pedidos"
}

// Un plato pasa de enviado a preparando y a listo en la cocina; el mozo lo marca entregado.
const (
	ItemEnviado    = "enviado"
	ItemPreparando = "preparando"
	ItemListo      = "listo"
	ItemEntregado  = "entregado"
	ItemAnulado    = "anulado"
)

// EnCocina son los estados de un plato que todavía no llegó a la mesa.
var EnCocina = []string{ItemEnviado, ItemPreparando, ItemListo}

type PedidoItem struct {
	ID         int64           `json:"id"`
	PedidoID   int64           `json:"pedido_id"`
	ProductoID int64           `json:"producto_id"`
	EstacionID *int64          `json:"estacion_id"`
	Nombre     string          `json:"nombre"`
	Precio     numeric.Decimal `json:"precio"`
	// Por dónde entró (mesa, llevar, delivery, qr) y la promoción que le toca: lo que descuenta
	// del subtotal. Se recalcula con cada ronda y al cobrar.
	Canal              *string              `json:"canal"`
	Promocion          *string              `json:"promocion"`
	PromocionDescuento numeric.Decimal      `json:"promocion_descuento"`
	Opciones           *db.JSON[[]Eleccion] `json:"opciones"`
	Cantidad           int                  `json:"cantidad"`
	Nota               *string              `json:"nota"`
	Comensal           *int                 `json:"comensal"`
	Ronda              int                  `json:"ronda"`
	Estado             string               `json:"estado"`
	PreparandoEn       *time.Time           `json:"preparando_en"`
	ListoEn            *time.Time           `json:"listo_en"`
	EntregadoEn        *time.Time           `json:"entregado_en"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`

	Pedido   *Pedido   `json:"pedido,omitzero" model:"belongs_to"`
	Estacion *Estacion `json:"estacion,omitzero" model:"belongs_to"`
}

func (PedidoItem) TableName() string {
	return "pedido_items"
}

func (i PedidoItem) Subtotal() numeric.Decimal {
	return i.Precio.Mul(numeric.FromInt(int64(i.Cantidad)))
}

func (i PedidoItem) Elecciones() []Eleccion {
	if i.Opciones == nil {
		return nil
	}

	return i.Opciones.V
}

// Descripcion es el nombre del plato con lo elegido, como sale en el comprobante.
func (i PedidoItem) Descripcion() string {
	return Describir(i.Nombre, i.Elecciones())
}
