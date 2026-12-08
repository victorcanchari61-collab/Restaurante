package mesas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/mesas"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.create")); err != nil {
		return web.Fail(err)
	}

	area, fail := areas.AreaDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := mesas.ValidarMesa(r, area.ID, nil)
	if err != nil {
		return web.Fail(err)
	}

	mesa := models.Mesa{AreaID: area.ID, Estado: models.MesaLibre}
	form.Fill(&mesa)
	if err := mesas.UbicarNueva(r, &mesa); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &mesa); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": mesa}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.edit")); err != nil {
		return web.Fail(err)
	}

	mesa, fail := mesas.MesaDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := mesas.ValidarMesa(r, mesa.AreaID, &mesa)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&mesa)
	if err := model.Save(r, &mesa); err != nil {
		return web.Fail(err)
	}
	mesa.Area = nil

	return web.JSON(map[string]any{"data": mesa})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.delete")); err != nil {
		return web.Fail(err)
	}

	mesa, fail := mesas.MesaDelUsuario(r)
	if fail != nil {
		return fail
	}

	if err := model.Delete(r, &mesa); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
