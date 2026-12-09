package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Un pedido delivery se prepara, sale con el repartidor y se entrega.
const (
	RepartoPreparando = "preparando"
	RepartoEnCamino   = "en_camino"
	RepartoEntregado  = "entregado"
)

var EstadosReparto = []string{RepartoPreparando, RepartoEnCamino, RepartoEntregado}

// CargoRepartidor es el cargo de los empleados que llevan los pedidos delivery.
const CargoRepartidor = "delivery"

// Zona es un área de reparto de la sucursal: lo que cuesta el envío y cuánto suele tardar.
type Zona struct {
	ID         int64           `json:"id"`
	SucursalID int64           `json:"sucursal_id"`
	Nombre     string          `json:"nombre"`
	Tarifa     numeric.Decimal `json:"tarifa"`
	Minutos    int             `json:"minutos"`
	Activo     bool            `json:"activo"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}
