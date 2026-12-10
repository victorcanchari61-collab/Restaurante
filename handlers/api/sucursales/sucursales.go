package sucursales

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/sucursales"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.list")); err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.Sucursal]().WithCount("users").OrderBy("nombre").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, err := model.FromRoute[models.Sucursal](r, "sucursal")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": sucursal})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.create")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[sucursales.SucursalForm]()
	if err != nil {
		return web.Fail(err)
	}

	var sucursal models.Sucursal
	form.Fill(&sucursal)
	if err := model.Create(r, &sucursal); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": sucursal}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.edit")); err != nil {
		return web.Fail(err)
	}

	sucursal, err := model.FromRoute[models.Sucursal](r, "sucursal")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[sucursales.SucursalForm]()
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&sucursal)
	if err := model.Save(r, &sucursal); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": sucursal})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.delete")); err != nil {
		return web.Fail(err)
	}

	sucursal, err := model.FromRoute[models.Sucursal](r, "sucursal")
	if err != nil {
		return web.Fail(err)
	}
	if fail := sucursales.SinCarta(r, sucursal.ID); fail != nil {
		return fail
	}

	if err := model.Delete(r, &sucursal); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
