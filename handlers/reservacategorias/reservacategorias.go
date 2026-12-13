// Package reservacategorias mantiene el catálogo de categorías de reserva de la empresa
// (cumpleaños, corporativo…); se administra desde la pantalla de Reservas.
package reservacategorias

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/models"
	"app/reglas"
)

type CategoriaForm struct {
	Nombre string  `json:"nombre"`
	Color  *string `json:"color"`
	Activo bool    `json:"activo"`

	actual *models.ReservaCategoria
}

func (f *CategoriaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(60),
			model.Unique[models.ReservaCategoria]().Ignore(f.actual).Message("Ya existe una categoría con ese nombre."),
		).Label("nombre"),
		rule.Field(&f.Color, reglas.Formato(`^#[0-9a-fA-F]{6}$`, "Elige un color como #2563eb.")).Label("color"),
	)
}

func guardar(r *web.Request, categoria *models.ReservaCategoria) *web.Response {
	form := CategoriaForm{actual: categoria}
	if categoria.ID == 0 {
		form.actual = nil
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	categoria.Nombre, categoria.Color, categoria.Activo = strings.TrimSpace(form.Nombre), activos.Limpio(form.Color), form.Activo

	return nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.ReservaCategoria, *web.Response) {
	var categoria models.ReservaCategoria
	if err := auth.Authorize(r, models.Can("reservacategoria.create")); err != nil {
		return categoria, web.Fail(err)
	}
	if fail := guardar(r, &categoria); fail != nil {
		return categoria, fail
	}
	if err := model.Create(r, &categoria); err != nil {
		return categoria, web.Fail(err)
	}

	return categoria, nil
}

func Actualizar(r *web.Request) (models.ReservaCategoria, *web.Response) {
	if err := auth.Authorize(r, models.Can("reservacategoria.edit")); err != nil {
		return models.ReservaCategoria{}, web.Fail(err)
	}
	categoria, err := model.FromRoute[models.ReservaCategoria](r, "categoria")
	if err != nil {
		return categoria, web.Fail(err)
	}
	if fail := guardar(r, &categoria); fail != nil {
		return categoria, fail
	}
	if err := model.Save(r, &categoria); err != nil {
		return categoria, web.Fail(err)
	}

	return categoria, nil
}

// Eliminar borra la categoría; sus reservas quedan sin categoría.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reservacategoria.delete")); err != nil {
		return web.Fail(err)
	}
	categoria, err := model.FromRoute[models.ReservaCategoria](r, "categoria")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &categoria); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Categoría creada")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Categoría actualizada")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Categoría eliminada")

	return web.Back()
}
