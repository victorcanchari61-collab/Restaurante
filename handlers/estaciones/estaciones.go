// Package estaciones guarda dónde se prepara cada producto de la carta de una sucursal.
package estaciones

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type EstacionForm struct {
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`

	sucursalID int64
	actual     *models.Estacion
}

func (f *EstacionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100),
			model.Unique[models.Estacion]().Where("sucursal_id", f.sucursalID).Ignore(f.actual).
				Message("Ya existe una estación con ese nombre en esta sucursal."),
		).Label("nombre"),
	)
}

func (f *EstacionForm) Fill(e *models.Estacion) {
	e.Nombre = f.Nombre
	e.Activo = f.Activo
}

// Validar valida el formulario de una estación nueva (actual nil) o existente de la sucursal.
func Validar(r *web.Request, sucursalID int64, actual *models.Estacion) (EstacionForm, error) {
	form := EstacionForm{sucursalID: sucursalID, actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

// DelUsuario trae la estación de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Estacion, *web.Response) {
	estacion, err := model.FromRoute[models.Estacion](r, "estacion")
	if err != nil {
		return estacion, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(estacion.SucursalID) {
		return estacion, web.Abort(http.StatusNotFound)
	}

	return estacion, nil
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Estacion, error) {
	return model.Query[models.Estacion]().WhereEq("sucursal_id", sucursalID).WithCount("productos").OrderBy("nombre").Get(ctx)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Estacion, *web.Response) {
	var estacion models.Estacion
	if err := auth.Authorize(r, models.Can("estacion.create")); err != nil {
		return estacion, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return estacion, fail
	}

	form, err := Validar(r, sucursal.ID, nil)
	if err != nil {
		return estacion, web.Fail(err)
	}

	estacion.SucursalID = sucursal.ID
	form.Fill(&estacion)
	if err := model.Create(r, &estacion); err != nil {
		return estacion, web.Fail(err)
	}

	return estacion, nil
}

func Actualizar(r *web.Request) (models.Estacion, *web.Response) {
	if err := auth.Authorize(r, models.Can("estacion.edit")); err != nil {
		return models.Estacion{}, web.Fail(err)
	}

	estacion, fail := DelUsuario(r)
	if fail != nil {
		return estacion, fail
	}

	form, err := Validar(r, estacion.SucursalID, &estacion)
	if err != nil {
		return estacion, web.Fail(err)
	}

	form.Fill(&estacion)
	if err := model.Save(r, &estacion); err != nil {
		return estacion, web.Fail(err)
	}

	return estacion, nil
}

// Eliminar borra la estación; sus productos quedan sin estación.
func Eliminar(r *web.Request) (models.Estacion, *web.Response) {
	if err := auth.Authorize(r, models.Can("estacion.delete")); err != nil {
		return models.Estacion{}, web.Fail(err)
	}

	estacion, fail := DelUsuario(r)
	if fail != nil {
		return estacion, fail
	}

	if err := model.Delete(r, &estacion); err != nil {
		return estacion, web.Fail(err)
	}

	return estacion, nil
}

// Index lleva a las estaciones de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "estaciones.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		estaciones []models.Estacion
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			estaciones, err = Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Estaciones/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"estaciones": estaciones,
	})
}

func Store(r *web.Request) *web.Response {
	estacion, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Estación creada")

	return web.RedirectRoute("estaciones.show", "sucursal", estacion.SucursalID)
}

func Update(r *web.Request) *web.Response {
	estacion, fail := Actualizar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Estación actualizada")

	return web.RedirectRoute("estaciones.show", "sucursal", estacion.SucursalID)
}

func Destroy(r *web.Request) *web.Response {
	estacion, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Estación eliminada")

	return web.RedirectRoute("estaciones.show", "sucursal", estacion.SucursalID)
}
