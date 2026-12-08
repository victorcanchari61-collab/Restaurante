package categorias

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type CategoriaForm struct {
	Nombre string `json:"nombre"`
	Orden  int    `json:"orden"`
	Activo bool   `json:"activo"`

	actual *models.Categoria
}

func (f *CategoriaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100),
			model.Unique[models.Categoria]().Ignore(f.actual).Message("Ya existe una categoría con ese nombre."),
		).Label("nombre"),
		rule.Field(&f.Orden, reglas.MinNumero(0)).Label("orden").Invalid(reglas.NoEsNumero),
	)
}

func (f *CategoriaForm) Fill(c *models.Categoria) {
	c.Nombre = f.Nombre
	c.Orden = f.Orden
	c.Activo = f.Activo
}

// Validar valida el formulario de una categoría nueva (actual nil) o existente.
func Validar(r *web.Request, actual *models.Categoria) (CategoriaForm, error) {
	form := CategoriaForm{actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

// Eliminar borra la categoría si ya no tiene productos; lo comparten la web y la API.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("categoria.delete")); err != nil {
		return web.Fail(err)
	}

	categoria, err := model.FromRoute[models.Categoria](r, "categoria")
	if err != nil {
		return web.Fail(err)
	}

	usada, err := model.Query[models.Producto]().WhereEq("categoria_id", categoria.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usada {
		return web.Invalid("categoria", "No puedes eliminar una categoría que tiene productos.")
	}

	if err := model.Delete(r, &categoria); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("categoria.create")); err != nil {
		return web.Fail(err)
	}

	form, err := Validar(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	var categoria models.Categoria
	form.Fill(&categoria)
	if err := model.Create(r, &categoria); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Categoría creada")

	return web.RedirectRoute("productos.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("categoria.edit")); err != nil {
		return web.Fail(err)
	}

	categoria, err := model.FromRoute[models.Categoria](r, "categoria")
	if err != nil {
		return web.Fail(err)
	}

	form, err := Validar(r, &categoria)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&categoria)
	if err := model.Save(r, &categoria); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Categoría actualizada")

	return web.RedirectRoute("productos.index")
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Categoría eliminada")

	return web.RedirectRoute("productos.index")
}
