package checklistshoy

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/auditorias"
	"app/models"
)

// Index son los checklists que llena la sucursal, con sus ítems, su último llenado y si hoy toca.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("auditoria.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := auditorias.DeHoy(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}
