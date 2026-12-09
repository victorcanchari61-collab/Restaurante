package models

import (
	"time"

	"go.laravel.com/numeric"
)

const (
	RequerimientoPendiente  = "pendiente"
	RequerimientoPorAprobar = "por_aprobar"
	RequerimientoAprobado   = "aprobado"
	RequerimientoRechazado  = "rechazado"
	RequerimientoAtendido   = "atendido"

	PrioridadNormal  = "normal"
	PrioridadUrgente = "urgente"
)

// UmbralGerencia es el total (en soles) desde el que un requerimiento, ya revisado en la
// sucursal, necesita además la aprobación de gerencia. Los bienes (lo que no es insumo) la
// necesitan siempre.
var UmbralGerencia = numeric.MustParse("500")

type Requerimiento struct {
	ID            int64           `json:"id"`
	SucursalID    int64           `json:"sucursal_id"`
	UserID        int64           `json:"user_id"`
	Estado        string          `json:"estado"`
	Prioridad     string          `json:"prioridad"`
	Nota          *string         `json:"nota"`
	Total         numeric.Decimal `json:"total"`
	RevisadoPor   *int64          `json:"revisado_por"`
	RevisadoEn    *time.Time      `json:"revisado_en"`
	AprobadoPor   *int64          `json:"aprobado_por"`
	AprobadoEn    *time.Time      `json:"aprobado_en"`
	RechazadoPor  *int64          `json:"rechazado_por"`
	RechazadoEn   *time.Time      `json:"rechazado_en"`
	MotivoRechazo *string         `json:"motivo_rechazo"`
	AtendidoPor   *int64          `json:"atendido_por"`
	AtendidoEn    *time.Time      `json:"atendido_en"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	User       *User               `json:"user,omitzero" model:"belongs_to"`
	Revisor    *User               `json:"revisor,omitzero" model:"belongs_to,foreign_key=revisado_por"`
	Aprobador  *User               `json:"aprobador,omitzero" model:"belongs_to,foreign_key=aprobado_por"`
	Rechazador *User               `json:"rechazador,omitzero" model:"belongs_to,foreign_key=rechazado_por"`
	Atendedor  *User               `json:"atendedor,omitzero" model:"belongs_to,foreign_key=atendido_por"`
	Items      []RequerimientoItem `json:"items,omitzero" model:"has_many"`
}

func (Requerimiento) TableName() string {
	return "requerimientos"
}

type RequerimientoItem struct {
	ID               int64            `json:"id"`
	RequerimientoID  int64            `json:"requerimiento_id"`
	InsumoID         *int64           `json:"insumo_id"`
	Descripcion      string           `json:"descripcion"`
	Unidad           string           `json:"unidad"`
	Cantidad         numeric.Decimal  `json:"cantidad"`
	CantidadAprobada *numeric.Decimal `json:"cantidad_aprobada"`
	CantidadRecibida *numeric.Decimal `json:"cantidad_recibida"`
	Costo            numeric.Decimal  `json:"costo"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (RequerimientoItem) TableName() string {
	return "requerimiento_items"
}

// Pedida es lo que se aprobó o, si aún no se revisa, lo que se pidió.
func (i RequerimientoItem) Pedida() numeric.Decimal {
	if i.CantidadAprobada != nil {
		return *i.CantidadAprobada
	}

	return i.Cantidad
}
