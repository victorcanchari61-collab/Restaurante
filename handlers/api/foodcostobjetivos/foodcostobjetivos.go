package foodcostobjetivos

import (
	"go.laravel.com/web"

	"app/handlers/foodcostobjetivos"
)

func Update(r *web.Request) *web.Response {
	sucursal, fail := foodcostobjetivos.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": sucursal})
}
