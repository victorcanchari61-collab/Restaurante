package estaciones

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/estaciones"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.list")); err != nil {
		return web.Fail(err)
	}

	list, err := estaciones.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.create")); err != nil {
		return web.Fail(err)
	}

	form, err := estaciones.Validar(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	var estacion models.Estacion
	form.Fill(&estacion)
	if err := model.Create(r, &estacion); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": estacion}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.edit")); err != nil {
		return web.Fail(err)
	}

	estacion, err := model.FromRoute[models.Estacion](r, "estacion")
	if err != nil {
		return web.Fail(err)
	}

	form, err := estaciones.Validar(r, &estacion)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&estacion)
	if err := model.Save(r, &estacion); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": estacion})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.delete")); err != nil {
		return web.Fail(err)
	}

	estacion, err := model.FromRoute[models.Estacion](r, "estacion")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &estacion); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
