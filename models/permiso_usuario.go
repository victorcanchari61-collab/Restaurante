package models

import "time"

const (
	// Se gasta al usarlo: "necesito anular ESTA boleta", no "quiero poder anular".
	AlcanceUnaVez = "una_vez"
	// Vale hasta una fecha y hora: cubrir un turno o un día.
	AlcanceTemporal = "temporal"
	// No vence. Si varias personas lo necesitan, debería ir en el rol.
	AlcancePermanente = "permanente"
)

var Alcances = []string{AlcanceUnaVez, AlcanceTemporal, AlcancePermanente}

// Un permiso que tiene una persona y su rol no le da. Solo suma: no existe la excepción
// que quita algo, así "¿por qué no puede?" se responde mirando un solo sitio.
type PermisoUsuario struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Permiso     string     `json:"permiso"`
	Alcance     string     `json:"alcance"`
	ExpiraEn    *time.Time `json:"expira_en"`
	Usos        int        `json:"usos"`
	OtorgadoPor *int64     `json:"otorgado_por"`
	Motivo      *string    `json:"motivo"`
	Revocado    bool       `json:"revocado"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User      *User `json:"user,omitzero" model:"belongs_to"`
	Otorgante *User `json:"otorgante,omitzero" model:"belongs_to,foreign_key=otorgado_por"`
}

func (PermisoUsuario) TableName() string {
	return "permisos_usuario"
}

// Vigente dice si ahora mismo sirve para algo.
func (p PermisoUsuario) Vigente(ahora time.Time) bool {
	if p.Revocado {
		return false
	}

	switch p.Alcance {
	case AlcanceUnaVez:
		return p.Usos == 0
	case AlcanceTemporal:
		return p.ExpiraEn != nil && p.ExpiraEn.After(ahora)
	default:
		return true
	}
}

const (
	SolicitudPendiente = "pendiente"
	SolicitudAprobada  = "aprobada"
	SolicitudRechazada = "rechazada"
)

type SolicitudPermiso struct {
	ID               int64      `json:"id"`
	UserID           int64      `json:"user_id"`
	Permiso          string     `json:"permiso"`
	Motivo           *string    `json:"motivo"`
	Estado           string     `json:"estado"`
	ResueltaPor      *int64     `json:"resuelta_por"`
	ResueltaEn       *time.Time `json:"resuelta_en"`
	Respuesta        *string    `json:"respuesta"`
	PermisoUsuarioID *int64     `json:"permiso_usuario_id"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (SolicitudPermiso) TableName() string {
	return "solicitudes_permiso"
}
