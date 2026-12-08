package areas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/models"
)

// Index devuelve el plano de la sucursal: sus áreas con sus mesas.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	plano, err := areas.Plano(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": plano})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("area.create")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := areas.ValidarArea(r, sucursal.ID, nil)
	if err != nil {
		return web.Fail(err)
	}

	area := models.Area{SucursalID: sucursal.ID}
	form.Fill(&area)
	if err := model.Create(r, &area); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": area}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("area.edit")); err != nil {
		return web.Fail(err)
	}

	area, fail := areas.AreaDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := areas.ValidarArea(r, area.SucursalID, &area)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&area)
	if err := model.Save(r, &area); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": area})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("area.delete")); err != nil {
		return web.Fail(err)
	}

	area, fail := areas.AreaDelUsuario(r)
	if fail != nil {
		return fail
	}

	if err := model.Delete(r, &area); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
