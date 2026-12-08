package accesos

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/accesos"
	"app/models"
)

// Lo de las cuatro pestañas: roles (en "data"), catálogo, horarios, usuarios, permisos sueltos y solicitudes.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("acceso.list")); err != nil {
		return web.Fail(err)
	}

	datos, err := accesos.Datos(r)
	if err != nil {
		return web.Fail(err)
	}
	datos["data"] = datos["roles"]
	delete(datos, "roles")

	return web.JSON(datos)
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
