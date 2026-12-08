package categorias

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/categorias"
	"app/models"
)

// Index devuelve la carta: las categorías en orden, cada una con sus productos.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.Categoria]().OrderBy("orden").OrderBy("nombre").With("productos").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("categoria.create")); err != nil {
		return web.Fail(err)
	}

	form, err := categorias.Validar(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	var categoria models.Categoria
	form.Fill(&categoria)
	if err := model.Create(r, &categoria); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": categoria}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("categoria.edit")); err != nil {
		return web.Fail(err)
	}

	categoria, err := model.FromRoute[models.Categoria](r, "categoria")
	if err != nil {
		return web.Fail(err)
	}

	form, err := categorias.Validar(r, &categoria)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&categoria)
	if err := model.Save(r, &categoria); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": categoria})
}

func Destroy(r *web.Request) *web.Response {
	if fail := categorias.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
