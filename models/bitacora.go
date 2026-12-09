package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	CanalWeb = "web"
	CanalAPI = "api"
)

// Bitacora es un cambio que alguien hizo en el sistema (o que intentó sin permiso): quién, en qué
// sucursal, qué módulo y acción, por qué ruta y con qué datos, sin los secretos.
type Bitacora struct {
	ID         int64                      `json:"id"`
	UserID     *int64                     `json:"user_id"`
	SucursalID *int64                     `json:"sucursal_id"`
	Modulo     string                     `json:"modulo"`
	Accion     string                     `json:"accion"`
	Ruta       *string                    `json:"ruta"`
	Metodo     string                     `json:"metodo"`
	URI        string                     `json:"uri" db:"uri"`
	Path       string                     `json:"path"`
	Parametros db.JSON[map[string]string] `json:"parametros"`
	Entrada    db.JSON[map[string]any]    `json:"entrada"`
	Canal      string                     `json:"canal"`
	IP         *string                    `json:"ip" db:"ip"`
	Agente     *string                    `json:"agente"`
	Estado     int                        `json:"estado"`
	CreatedAt  time.Time                  `json:"created_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
}

func (Bitacora) TableName() string {
	return "bitacora"
}
