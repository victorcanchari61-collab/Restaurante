package accesos

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/accesos"
	"app/handlers/roles"
	"app/models"
)

// El catálogo de pantallas y acciones, y lo que tiene cada rol.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("acceso.list")); err != nil {
		return web.Fail(err)
	}

	lista, err := roles.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data":     lista,
		"catalogo": models.Catalogo,
		"acciones": models.Acciones,
	})
}

func Update(r *web.Request) *web.Response {
	if fail := accesos.Guardar(r); fail != nil {
		return fail
	}

	role, err := model.Query[models.Role]().With("permissions").Find(r, r.PathValue("role"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": role})
}
