package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Un traslado nace como borrador (aún no mueve stock), sale del origen al enviarse y entra al destino
// al recibirse. Se anula mientras no llegue: si ya había salido, el stock vuelve al origen.
const (
	TrasladoBorrador = "borrador"
	TrasladoEnviado  = "enviado"
	TrasladoRecibido = "recibido"
	TrasladoAnulado  = "anulado"
)

// Traslado lleva insumos de una sucursal a otra. Total es lo que valía al costo lo enviado y
// Faltante, lo que no llegó.
type Traslado struct {
	ID              int64           `json:"id"`
	OrigenID        int64           `json:"origen_id"`
	DestinoID       int64           `json:"destino_id"`
	UserID          *int64          `json:"user_id"`
	RequerimientoID *int64          `json:"requerimiento_id"`
	Estado          string          `json:"estado"`
	Nota            *string         `json:"nota"`
	Total           numeric.Decimal `json:"total" db:",default"`
	Faltante        numeric.Decimal `json:"faltante" db:",default"`
	EnviadoPor      *int64          `json:"enviado_por"`
	EnviadoEn       *time.Time      `json:"enviado_en"`
	RecibidoPor     *int64          `json:"recibido_por"`
	RecibidoEn      *time.Time      `json:"recibido_en"`
	NotaRecepcion   *string         `json:"nota_recepcion"`
	AnuladoPor      *int64          `json:"anulado_por"`
	AnuladoEn       *time.Time      `json:"anulado_en"`
	MotivoAnulacion *string         `json:"motivo_anulacion"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Origen   *Sucursal      `json:"origen,omitzero" model:"belongs_to,foreign_key=origen_id"`
	Destino  *Sucursal      `json:"destino,omitzero" model:"belongs_to,foreign_key=destino_id"`
	User     *User          `json:"user,omitzero" model:"belongs_to"`
	Enviador *User          `json:"enviador,omitzero" model:"belongs_to,foreign_key=enviado_por"`
	Receptor *User          `json:"receptor,omitzero" model:"belongs_to,foreign_key=recibido_por"`
	Anulador *User          `json:"anulador,omitzero" model:"belongs_to,foreign_key=anulado_por"`
	Items    []TrasladoItem `json:"items,omitzero" model:"has_many"`
}

func (Traslado) TableName() string {
	return "traslados"
}

// TrasladoItem es un insumo del traslado: cuánto se envió y, al enviarse, a qué costo salió y el
// vencimiento más cercano de los lotes de donde salió; al recibirse, cuánto llegó.
type TrasladoItem struct {
	ID                  int64            `json:"id"`
	TrasladoID          int64            `json:"traslado_id"`
	InsumoID            int64            `json:"insumo_id"`
	RequerimientoItemID *int64           `json:"requerimiento_item_id"`
	LoteID              *int64           `json:"lote_id"`
	Cantidad            numeric.Decimal  `json:"cantidad"`
	Costo               numeric.Decimal  `json:"costo" db:",default"`
	VenceEn             *date.Date       `json:"vence_en"`
	Codigo              *string          `json:"codigo"`
	CantidadRecibida    *numeric.Decimal `json:"cantidad_recibida"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`

	Insumo *Insumo     `json:"insumo,omitzero" model:"belongs_to"`
	Lote   *InsumoLote `json:"lote,omitzero" model:"belongs_to,foreign_key=lote_id"`
}

func (TrasladoItem) TableName() string {
	return "traslado_items"
}

// Faltante es lo enviado que no llegó; cero mientras no se reciba.
func (i TrasladoItem) Faltante() numeric.Decimal {
	if i.CantidadRecibida == nil {
		return numeric.Decimal{}.Round(3)
	}

	return i.Cantidad.Sub(*i.CantidadRecibida).Round(3)
}
