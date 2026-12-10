package cierrescaja

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/cierrescaja"
	"app/models"
)

// Index lista los turnos de caja de la sucursal en el periodo, con sus totales y su resumen por día.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("caja.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	historial, fail := cierrescaja.Buscar(r, sucursal.ID)
	if fail != nil {
		return fail
	}
	cajeros, err := cierrescaja.Cajeros(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data":    historial.Cierres,
		"resumen": historial.Resumen,
		"por_dia": historial.PorDia,
		"filtros": historial.Filtros,
		"cajeros": cajeros,
	})
}
