package modificadores

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/modificadores"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("modificador.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	list, err := modificadores.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("modificador.list")); err != nil {
		return web.Fail(err)
	}

	grupo, fail := modificadores.DelUsuario(r)
	if fail != nil {
		return fail
	}

	return conOpciones(r, grupo, http.StatusOK)
}

func Store(r *web.Request) *web.Response {
	grupo, fail := modificadores.Crear(r)
	if fail != nil {
		return fail
	}

	return conOpciones(r, grupo, http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	grupo, fail := modificadores.Actualizar(r)
	if fail != nil {
		return fail
	}

	return conOpciones(r, grupo, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := modificadores.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

func conOpciones(r *web.Request, grupo models.ModificadorGrupo, estado int) *web.Response {
	grupo, err := modificadores.ConOpciones(r, grupo.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": grupo}).WithStatus(estado)
}
