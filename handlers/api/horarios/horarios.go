package horarios

import (
	"slices"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/horarios"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	if fail := horarios.Guardar(r); fail != nil {
		return fail
	}

	id, _ := strconv.ParseInt(r.PathValue("role"), 10, 64)
	lista, err := models.PermisosDeRoles(r, id)
	if err != nil {
		return web.Fail(err)
	}
	lista = slices.DeleteFunc(lista, func(p models.PermisoDeRol) bool { return p.HoraDesde == nil && p.HoraHasta == nil })

	return web.JSON(map[string]any{"data": lista})
}
