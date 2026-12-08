package permisosusuario

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/permisosusuario"
)

func Store(r *web.Request) *web.Response {
	creados, fail := permisosusuario.Conceder(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": creados}).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	permiso, fail := permisosusuario.Revocar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": permiso})
}
