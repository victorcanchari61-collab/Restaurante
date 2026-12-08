package productos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/productos"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.Producto]().With("categoria", "estacion").OrderBy("nombre").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	producto, err := model.FromRoute[models.Producto](r, "producto")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": producto})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.create")); err != nil {
		return web.Fail(err)
	}

	form, err := productos.Validar(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	var producto models.Producto
	form.Fill(&producto)
	if err := model.Create(r, &producto); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": producto}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.edit")); err != nil {
		return web.Fail(err)
	}

	producto, err := model.FromRoute[models.Producto](r, "producto")
	if err != nil {
		return web.Fail(err)
	}

	form, err := productos.Validar(r, &producto)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&producto)
	if err := model.Save(r, &producto); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": producto})
}

func Destroy(r *web.Request) *web.Response {
	if fail := productos.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
