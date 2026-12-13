package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

const (
	PedidoQrPendiente  = "pendiente"
	PedidoQrConfirmado = "confirmado"
	PedidoQrRechazado  = "rechazado"
)

// Lo que ve el cliente de su pedido QR ya confirmado, según cómo van sus platos en cocina.
const (
	SeguimientoPreparando = "preparando"
	SeguimientoListo      = "listo"
	SeguimientoServido    = "servido"
	SeguimientoAnulado    = "anulado"
)

// Límites de un pedido desde la carta QR, para que nadie llene la cocina de platos en broma.
const (
	MaxLineasQR        = 20
	MaxCantidadQR      = 10
	MaxPlatosQR        = 30
	MaxPendientesQR    = 3
	PedidosQRPorMinuto = 10
)

// PedidoQr es lo que un cliente pide desde la carta QR de su mesa. No va directo a cocina: el
// personal lo confirma (y sus platos entran al pedido de la mesa como una ronda) o lo rechaza.
type PedidoQr struct {
	ID            int64           `json:"id"`
	SucursalID    int64           `json:"sucursal_id"`
	MesaID        int64           `json:"mesa_id"`
	Codigo        string          `json:"-"`
	ClienteNombre *string         `json:"cliente_nombre"`
	Total         numeric.Decimal `json:"total"`
	Estado        string          `json:"estado"`
	PedidoID      *int64          `json:"pedido_id"`
	Ronda         *int            `json:"ronda"`
	UserID        *int64          `json:"user_id"`
	Motivo        *string         `json:"motivo"`
	ResueltoEn    *time.Time      `json:"resuelto_en"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	Mesa  *Mesa          `json:"mesa,omitzero" model:"belongs_to"`
	User  *User          `json:"user,omitzero" model:"belongs_to"`
	Items []PedidoQrItem `json:"items,omitzero" model:"has_many"`
}

func (PedidoQr) TableName() string {
	return "pedidos_qr"
}

type PedidoQrItem struct {
	ID         int64                `json:"id"`
	PedidoQrID int64                `json:"pedido_qr_id"`
	ProductoID int64                `json:"producto_id"`
	Nombre     string               `json:"nombre"`
	Precio     numeric.Decimal      `json:"precio"`
	Opciones   *db.JSON[[]Eleccion] `json:"opciones"`
	Cantidad   int                  `json:"cantidad"`
	Nota       *string              `json:"nota"`
	CreatedAt  time.Time            `json:"created_at"`
	UpdatedAt  time.Time            `json:"updated_at"`
}

func (PedidoQrItem) TableName() string {
	return "pedido_qr_items"
}

func (i PedidoQrItem) Subtotal() numeric.Decimal {
	return i.Precio.Mul(numeric.FromInt(int64(i.Cantidad)))
}

func (i PedidoQrItem) Elecciones() []Eleccion {
	if i.Opciones == nil {
		return nil
	}

	return i.Opciones.V
}

// Seguimiento dice cómo va un pedido QR confirmado, a partir de los platos de su ronda (sin los
// anulados): todos entregados es servido; todos listos o entregados, listo; alguno ya tocado por
// la cocina, preparando; si no, sigue confirmado.
func Seguimiento(items []PedidoItem) string {
	var vivos, listos, entregados, tocados int
	for _, i := range items {
		switch i.Estado {
		case ItemAnulado:
			continue
		case ItemEntregado:
			entregados++
			listos++
			tocados++
		case ItemListo:
			listos++
			tocados++
		case ItemPreparando:
			tocados++
		}
		vivos++
	}

	switch {
	case vivos == 0:
		return SeguimientoAnulado
	case entregados == vivos:
		return SeguimientoServido
	case listos == vivos:
		return SeguimientoListo
	case tocados > 0:
		return SeguimientoPreparando
	}

	return PedidoQrConfirmado
}
