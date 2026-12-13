// Package reservacategorias expone a la API las categorías de reserva y cuántas reservas juntó
// cada una en un periodo.
package reservacategorias

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/reservacategorias"
	"app/handlers/reservas"
	"app/models"
)

// Index devuelve las categorías con las reservas y personas de la sucursal en el periodo
// (?desde=&hasta=; por defecto el mes en curso).
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reserva.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	desde, hasta := reservas.PeriodoDe(r, reservas.FechaDe(r))
	resumen, err := reservas.PorCategoria(r, sucursal.ID, desde, hasta)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": resumen})
}

func Store(r *web.Request) *web.Response {
	categoria, fail := reservacategorias.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": categoria}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	categoria, fail := reservacategorias.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": categoria})
}

func Destroy(r *web.Request) *web.Response {
	if fail := reservacategorias.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
