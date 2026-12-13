package asistencias

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/asistencias"
	"app/handlers/empleados"
	"app/handlers/reservas"
	"app/handlers/turnos"
	"app/models"
)

// Index devuelve las marcas de un día (?fecha=AAAA-MM-DD; por defecto hoy) y cómo cumplió cada
// empleado su turno de ese día.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("asistencia.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	fecha := reservas.FechaDe(r)
	lista, err := asistencias.DelDia(r, sucursal.ID, fecha)
	if err != nil {
		return web.Fail(err)
	}
	personal, err := empleados.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}
	puntualidad, err := turnos.Puntualidad(r, sucursal.ID, fecha, personal, lista)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista, "puntualidad": puntualidad})
}

func Store(r *web.Request) *web.Response {
	asistencia, fail := asistencias.MarcarOtro(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": asistencia}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	asistencia, fail := asistencias.Corregir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": asistencia})
}

// Propia marca al empleado unido al usuario del token.
func Propia(r *web.Request) *web.Response {
	asistencia, fail := asistencias.MarcarPropia(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": asistencia}).WithStatus(http.StatusCreated)
}
