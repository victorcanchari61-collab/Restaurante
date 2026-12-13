// Package auditoriadetalles muestra un checklist llenado con cada respuesta, para el detalle del
// historial.
package auditoriadetalles

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Detalle lo comparten la web y la API; lo de otra sucursal responde 404.
func Detalle(r *web.Request) (models.ChecklistRegistro, *web.Response) {
	if err := auth.Authorize(r, models.Can("auditoria.list")); err != nil {
		return models.ChecklistRegistro{}, web.Fail(err)
	}

	registro, err := model.Query[models.ChecklistRegistro]().With("user").
		WithQuery("respuestas", func(q *model.Builder[models.ChecklistRespuesta]) *model.Builder[models.ChecklistRespuesta] {
			return q.OrderBy("orden")
		}).
		FromRoute(r, "registro")
	if err != nil {
		return registro, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(registro.SucursalID) {
		return registro, web.Abort(http.StatusNotFound)
	}

	return registro, nil
}

func Show(r *web.Request) *web.Response {
	registro, fail := Detalle(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": registro})
}
