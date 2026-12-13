package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	ItemSiNo   = "si_no"
	ItemNumero = "numero"
	ItemTexto  = "texto"

	FrecuenciaDiaria  = "diario"
	FrecuenciaSemanal = "semanal"
	FrecuenciaLibre   = "libre"
)

var (
	TiposChecklist       = []string{"apertura", "cierre", "limpieza", "inocuidad", "otro"}
	TiposItemChecklist   = []string{ItemSiNo, ItemNumero, ItemTexto}
	FrecuenciasChecklist = []string{FrecuenciaDiaria, FrecuenciaSemanal, FrecuenciaLibre}
)

// Checklist es una plantilla de la empresa (Apertura, Limpieza, Inocuidad/BPM) que llenan las
// sucursales que la tienen asignada, cada día, cada semana o cuando toque (libre).
type Checklist struct {
	ID         int64     `json:"id"`
	Nombre     string    `json:"nombre"`
	Tipo       string    `json:"tipo"`
	Frecuencia string    `json:"frecuencia"`
	Activo     bool      `json:"activo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Items          []ChecklistItem     `json:"items,omitzero" model:"has_many"`
	Sucursales     []Sucursal          `json:"sucursales,omitzero" model:"belongs_to_many"`
	RegistrosCount *int                `json:"registros_count,omitzero" model:"count"`
	Registros      []ChecklistRegistro `json:"registros,omitzero" model:"has_many"`
}

func (Checklist) TableName() string {
	return "checklists"
}

// ChecklistItem es una pregunta: sí/no (cumple con sí), un número (cumple dentro de su rango, como
// una temperatura de 0 a 5 °C) o un texto libre, que no se evalúa.
type ChecklistItem struct {
	ID          int64            `json:"id"`
	ChecklistID int64            `json:"checklist_id"`
	Orden       int              `json:"orden"`
	Texto       string           `json:"texto"`
	Tipo        string           `json:"tipo"`
	Minimo      *numeric.Decimal `json:"minimo"`
	Maximo      *numeric.Decimal `json:"maximo"`
	Unidad      *string          `json:"unidad"`
	Requerido   bool             `json:"requerido"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

func (ChecklistItem) TableName() string {
	return "checklist_items"
}

// ChecklistRegistro es una vez que una sucursal llenó un checklist: quién, qué día y cuánto cumplió.
type ChecklistRegistro struct {
	ID           int64           `json:"id"`
	ChecklistID  int64           `json:"checklist_id"`
	SucursalID   int64           `json:"sucursal_id"`
	UserID       *int64          `json:"user_id"`
	Nombre       string          `json:"nombre"`
	Tipo         string          `json:"tipo"`
	Fecha        date.Date       `json:"fecha"`
	Evaluados    int             `json:"evaluados"`
	Cumplidos    int             `json:"cumplidos"`
	FueraDeRango int             `json:"fuera_de_rango"`
	Puntaje      numeric.Decimal `json:"puntaje"`
	Observacion  *string         `json:"observacion"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	User       *User                `json:"user,omitzero" model:"belongs_to"`
	Respuestas []ChecklistRespuesta `json:"respuestas,omitzero" model:"has_many,foreign_key=registro_id"`
}

func (ChecklistRegistro) TableName() string {
	return "checklist_registros"
}

// ChecklistRespuesta guarda la respuesta junto con una copia del ítem tal como estaba al llenarse.
type ChecklistRespuesta struct {
	ID         int64            `json:"id"`
	RegistroID int64            `json:"registro_id"`
	ItemID     *int64           `json:"item_id"`
	Orden      int              `json:"orden"`
	Texto      string           `json:"texto"`
	Tipo       string           `json:"tipo"`
	Minimo     *numeric.Decimal `json:"minimo"`
	Maximo     *numeric.Decimal `json:"maximo"`
	Unidad     *string          `json:"unidad"`
	Si         *bool            `json:"si"`
	Numero     *numeric.Decimal `json:"numero"`
	Respuesta  *string          `json:"respuesta"`
	Cumple     *bool            `json:"cumple"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

func (ChecklistRespuesta) TableName() string {
	return "checklist_respuestas"
}

// Evaluar dice si la respuesta cumple; nil si el ítem no se evalúa o quedó sin responder.
func (r ChecklistRespuesta) Evaluar() *bool {
	var cumple bool
	switch {
	case r.Tipo == ItemSiNo && r.Si != nil:
		cumple = *r.Si
	case r.Tipo == ItemNumero && r.Numero != nil && (r.Minimo != nil || r.Maximo != nil):
		cumple = (r.Minimo == nil || r.Numero.Cmp(*r.Minimo) >= 0) && (r.Maximo == nil || r.Numero.Cmp(*r.Maximo) <= 0)
	default:
		return nil
	}

	return &cumple
}

// Calificar evalúa las respuestas y deja en el registro cuántas se evaluaron, cuántas cumplieron,
// cuántos números salieron de rango y el puntaje (% de cumplidas; 100 si nada se evalúa).
func (c *ChecklistRegistro) Calificar(respuestas []ChecklistRespuesta) {
	c.Evaluados, c.Cumplidos, c.FueraDeRango = 0, 0, 0
	for i := range respuestas {
		cumple := respuestas[i].Evaluar()
		respuestas[i].Cumple = cumple
		if cumple == nil {
			continue
		}
		c.Evaluados++
		if *cumple {
			c.Cumplidos++
		} else if respuestas[i].Tipo == ItemNumero {
			c.FueraDeRango++
		}
	}

	cien := numeric.FromInt(100)
	c.Puntaje = cien.Round(2)
	if c.Evaluados > 0 {
		c.Puntaje = numeric.FromInt(int64(c.Cumplidos)).Mul(cien).Div(numeric.FromInt(int64(c.Evaluados)), 2)
	}
}
