package cajas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/cajas"
	"app/models"
)

// Show devuelve el turno de la caja abierta de la sucursal (o null si no hay caja abierta) y lo que
// hace falta para abrirla: el fondo que dejó el último cierre y el saldo de la bóveda.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("caja.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	turno, err := cajas.TurnoActual(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}
	apertura, err := cajas.AperturaDe(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": turno, "apertura": apertura, "denominaciones": models.Denominaciones})
}

func Store(r *web.Request) *web.Response {
	caja, fail := cajas.Abrir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": caja}).WithStatus(http.StatusCreated)
}
