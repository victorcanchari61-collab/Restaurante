package usuarios

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/usuarios"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("user.list")); err != nil {
		return web.Fail(err)
	}

	lista, err := model.Query[models.User]().With("roles", "sucursal").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	usuario, fail := usuarios.Crear(r)
	if fail != nil {
		return fail
	}

	return conRoles(r, usuario, http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	usuario, fail := usuarios.Editar(r)
	if fail != nil {
		return fail
	}

	return conRoles(r, usuario, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	if fail := usuarios.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

func conRoles(r *web.Request, usuario models.User, status int) *web.Response {
	if err := model.Load(r, &usuario, "roles", "sucursal"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": usuario}).WithStatus(status)
}
