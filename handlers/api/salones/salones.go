// Package salones dice a la API qué salones privados tiene la sucursal y qué los ocupa en un día.
package salones

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/reservas"
	"app/models"
)

// Index devuelve los salones privados activos con las reservas que los ocupan en la fecha
// (?fecha=AAAA-MM-DD; por defecto hoy): las del salón y las de sus mesas.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reserva.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	salones, err := reservas.Salones(r, sucursal.ID, reservas.FechaDe(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": salones})
}
