package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	CadaDias    = "dias"
	CadaSemanas = "semanas"
	CadaMeses   = "meses"

	MantenimientoPreventivo = "preventivo"
	MantenimientoCorrectivo = "correctivo"

	// Días antes de su fecha en que un mantenimiento empieza a avisar.
	DiasMantenimiento = 3
)

var (
	UnidadesFrecuencia = []string{CadaDias, CadaSemanas, CadaMeses}
	TiposMantenimiento = []string{MantenimientoPreventivo, MantenimientoCorrectivo}
)

// MantenimientoPlan es una tarea que se le hace a un bien cada cierto tiempo (limpiar la campana
// cada 2 semanas, cambiar el filtro cada 3 meses).
type MantenimientoPlan struct {
	ID            int64            `json:"id"`
	ActivoID      int64            `json:"activo_id"`
	Tarea         string           `json:"tarea"`
	Cada          int              `json:"cada"`
	Unidad        string           `json:"unidad"`
	Desde         date.Date        `json:"desde"`
	UltimoEn      *date.Date       `json:"ultimo_en"`
	ProximaEn     date.Date        `json:"proxima_en"`
	ResponsableID *int64           `json:"responsable_id"`
	ProveedorID   *int64           `json:"proveedor_id"`
	CostoEstimado *numeric.Decimal `json:"costo_estimado"`
	Activo        bool             `json:"activo"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`

	Bien        *Activo    `json:"bien,omitzero" model:"belongs_to,foreign_key=activo_id"`
	Responsable *User      `json:"responsable,omitzero" model:"belongs_to,foreign_key=responsable_id"`
	Proveedor   *Proveedor `json:"proveedor,omitzero" model:"belongs_to"`

	Mantenimientos []Mantenimiento `json:"mantenimientos,omitzero" model:"has_many,foreign_key=plan_id"`
}

func (MantenimientoPlan) TableName() string {
	return "mantenimiento_planes"
}

// Siguiente es cuándo toca otra vez, contando desde la última vez que se hizo o, si nunca, desde
// su inicio.
func (p MantenimientoPlan) Siguiente() date.Date {
	base := p.Desde
	if p.UltimoEn != nil {
		base = *p.UltimoEn
	}
	switch p.Unidad {
	case CadaSemanas:
		return base.AddDays(7 * p.Cada)
	case CadaMeses:
		return base.AddMonths(p.Cada)
	default:
		return base.AddDays(p.Cada)
	}
}

// Mantenimiento es lo que se le hizo a un bien: preventivo si cumple un plan, correctivo si fue
// una reparación.
type Mantenimiento struct {
	ID          int64           `json:"id"`
	SucursalID  int64           `json:"sucursal_id"`
	ActivoID    int64           `json:"activo_id"`
	PlanID      *int64          `json:"plan_id"`
	UserID      *int64          `json:"user_id"`
	Tipo        string          `json:"tipo"`
	Fecha       date.Date       `json:"fecha"`
	Descripcion string          `json:"descripcion"`
	Costo       numeric.Decimal `json:"costo"`
	ProveedorID *int64          `json:"proveedor_id"`
	TipoDoc     string          `json:"tipo_doc"`
	Numero      *string         `json:"numero"`
	GastoID     *int64          `json:"gasto_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Bien      *Activo            `json:"bien,omitzero" model:"belongs_to,foreign_key=activo_id"`
	Plan      *MantenimientoPlan `json:"plan,omitzero" model:"belongs_to"`
	User      *User              `json:"user,omitzero" model:"belongs_to"`
	Proveedor *Proveedor         `json:"proveedor,omitzero" model:"belongs_to"`
	Gasto     *Gasto             `json:"gasto,omitzero" model:"belongs_to"`
}

func (Mantenimiento) TableName() string {
	return "mantenimientos"
}
