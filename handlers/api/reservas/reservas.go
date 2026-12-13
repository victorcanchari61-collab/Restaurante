package reservas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/reservas"
	"app/models"
)

// Index devuelve las reservas de un día (?fecha=AAAA-MM-DD; por defecto hoy), o solo las de una
// categoría (?categoria_id=).
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reserva.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := reservas.DelDia(r, sucursal.ID, reservas.FechaDe(r), reservas.CategoriaDe(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	reserva, fail := reservas.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": reserva}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	reserva, fail := reservas.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": reserva})
}

func Destroy(r *web.Request) *web.Response {
	if fail := reservas.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
