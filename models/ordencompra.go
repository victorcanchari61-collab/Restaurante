package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// La orden de compra nace como borrador (se edita o se borra), se aprueba, se envía al proveedor y
// queda parcial o recibida según lo que llega a cada sucursal. Se anula mientras no haya llegado nada.
const (
	OrdenBorrador = "borrador"
	OrdenAprobada = "aprobada"
	OrdenEnviada  = "enviada"
	OrdenParcial  = "parcial"
	OrdenRecibida = "recibida"
	OrdenAnulada  = "anulada"
)

// OrdenCompra es un pedido central de la empresa a un proveedor. Lo que llega a cada sucursal se
// registra como una compra de esa sucursal (Recepciones), que es la que se paga y se debe.
type OrdenCompra struct {
	ID              int64           `json:"id"`
	ProveedorID     int64           `json:"proveedor_id"`
	UserID          *int64          `json:"user_id"`
	Estado          string          `json:"estado"`
	Fecha           date.Date       `json:"fecha"`
	EntregaEn       *date.Date      `json:"entrega_en"`
	Condicion       string          `json:"condicion"`
	Nota            *string         `json:"nota"`
	Total           numeric.Decimal `json:"total" db:",default"`
	AprobadoPor     *int64          `json:"aprobado_por"`
	AprobadoEn      *time.Time      `json:"aprobado_en"`
	EnviadoPor      *int64          `json:"enviado_por"`
	EnviadoEn       *time.Time      `json:"enviado_en"`
	AnuladoPor      *int64          `json:"anulado_por"`
	AnuladoEn       *time.Time      `json:"anulado_en"`
	MotivoAnulacion *string         `json:"motivo_anulacion"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Proveedor      *Proveedor             `json:"proveedor,omitzero" model:"belongs_to"`
	User           *User                  `json:"user,omitzero" model:"belongs_to"`
	Aprobador      *User                  `json:"aprobador,omitzero" model:"belongs_to,foreign_key=aprobado_por"`
	Enviador       *User                  `json:"enviador,omitzero" model:"belongs_to,foreign_key=enviado_por"`
	Anulador       *User                  `json:"anulador,omitzero" model:"belongs_to,foreign_key=anulado_por"`
	Items          []OrdenCompraItem      `json:"items,omitzero" model:"has_many"`
	Requerimientos []Requerimiento        `json:"requerimientos,omitzero" model:"belongs_to_many"`
	Recepciones    []OrdenCompraRecepcion `json:"recepciones,omitzero" model:"has_many"`
}

func (OrdenCompra) TableName() string {
	return "ordenes_compra"
}

// PorRecibir dice si la orden espera mercadería: ya se envió y aún falta algo.
func (o OrdenCompra) PorRecibir() bool {
	return o.Estado == OrdenEnviada || o.Estado == OrdenParcial
}

// OrdenCompraItem es un insumo de la orden al precio pactado; Cantidad es la suma de sus destinos.
type OrdenCompraItem struct {
	ID            int64           `json:"id"`
	OrdenCompraID int64           `json:"orden_compra_id"`
	InsumoID      int64           `json:"insumo_id"`
	Descripcion   string          `json:"descripcion"`
	Unidad        string          `json:"unidad"`
	Cantidad      numeric.Decimal `json:"cantidad"`
	Costo         numeric.Decimal `json:"costo"`
	Subtotal      numeric.Decimal `json:"subtotal"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	Insumo   *Insumo              `json:"insumo,omitzero" model:"belongs_to"`
	Destinos []OrdenCompraDestino `json:"destinos,omitzero" model:"has_many"`
}

func (OrdenCompraItem) TableName() string {
	return "orden_compra_items"
}

// OrdenCompraDestino es cuánto de un ítem va a una sucursal y cuánto le llegó ya.
type OrdenCompraDestino struct {
	ID                int64           `json:"id"`
	OrdenCompraID     int64           `json:"orden_compra_id"`
	OrdenCompraItemID int64           `json:"orden_compra_item_id"`
	SucursalID        int64           `json:"sucursal_id"`
	Cantidad          numeric.Decimal `json:"cantidad"`
	Recibida          numeric.Decimal `json:"recibida" db:",default"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`

	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
}

func (OrdenCompraDestino) TableName() string {
	return "orden_compra_destinos"
}

// Pendiente es lo que aún no llega a la sucursal.
func (d OrdenCompraDestino) Pendiente() numeric.Decimal {
	falta := d.Cantidad.Sub(d.Recibida)
	if falta.Sign() < 0 {
		return numeric.Decimal{}
	}

	return falta.Round(3)
}

// OrdenCompraRecepcion es lo que llegó de la orden a una sucursal, con la compra que lo registró.
type OrdenCompraRecepcion struct {
	ID            int64     `json:"id"`
	OrdenCompraID int64     `json:"orden_compra_id"`
	SucursalID    int64     `json:"sucursal_id"`
	CompraID      int64     `json:"compra_id"`
	UserID        *int64    `json:"user_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Sucursal *Sucursal                  `json:"sucursal,omitzero" model:"belongs_to"`
	Compra   *Compra                    `json:"compra,omitzero" model:"belongs_to"`
	User     *User                      `json:"user,omitzero" model:"belongs_to"`
	Items    []OrdenCompraRecepcionItem `json:"items,omitzero" model:"has_many"`
}

func (OrdenCompraRecepcion) TableName() string {
	return "orden_compra_recepciones"
}

type OrdenCompraRecepcionItem struct {
	ID                     int64           `json:"id"`
	OrdenCompraRecepcionID int64           `json:"orden_compra_recepcion_id"`
	OrdenCompraDestinoID   int64           `json:"orden_compra_destino_id"`
	Cantidad               numeric.Decimal `json:"cantidad"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

func (OrdenCompraRecepcionItem) TableName() string {
	return "orden_compra_recepcion_items"
}
