package estaciones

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

type EstacionForm struct {
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`

	actual *models.Estacion
}

func (f *EstacionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100),
			model.Unique[models.Estacion]().Ignore(f.actual).Message("Ya existe una estación con ese nombre."),
		).Label("nombre"),
	)
}

func (f *EstacionForm) Fill(e *models.Estacion) {
	e.Nombre = f.Nombre
	e.Activo = f.Activo
}

// Validar valida el formulario de una estación nueva (actual nil) o existente.
func Validar(r *web.Request, actual *models.Estacion) (EstacionForm, error) {
	form := EstacionForm{actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

func Listado(r *web.Request) ([]models.Estacion, error) {
	return model.Query[models.Estacion]().WithCount("productos").OrderBy("nombre").Get(r)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.list")); err != nil {
		return web.Fail(err)
	}

	estaciones, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Estaciones/Index", inertia.Props{"estaciones": estaciones})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.create")); err != nil {
		return web.Fail(err)
	}

	form, err := Validar(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	var estacion models.Estacion
	form.Fill(&estacion)
	if err := model.Create(r, &estacion); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Estación creada")

	return web.RedirectRoute("estaciones.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.edit")); err != nil {
		return web.Fail(err)
	}

	estacion, err := model.FromRoute[models.Estacion](r, "estacion")
	if err != nil {
		return web.Fail(err)
	}

	form, err := Validar(r, &estacion)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&estacion)
	if err := model.Save(r, &estacion); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Estación actualizada")

	return web.RedirectRoute("estaciones.index")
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

	inertia.Flash(r, "toast", "Estación eliminada")

	return web.RedirectRoute("estaciones.index")
}
