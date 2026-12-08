package areas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type AreaForm struct {
	Nombre string `json:"nombre"`
	Orden  int    `json:"orden"`
	Activo bool   `json:"activo"`

	sucursalID int64
	actual     *models.Area
}

func (f *AreaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100),
			model.Unique[models.Area]().Where("sucursal_id", f.sucursalID).Ignore(f.actual).
				Message("Ya existe un área con ese nombre en esta sucursal."),
		).Label("nombre"),
		rule.Field(&f.Orden, reglas.MinNumero(0)).Label("orden").Invalid(reglas.NoEsNumero),
	)
}

// ValidarArea valida el formulario de un área nueva (actual nil) o existente de la sucursal.
func ValidarArea(r *web.Request, sucursalID int64, actual *models.Area) (AreaForm, error) {
	form := AreaForm{sucursalID: sucursalID, actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

func (f *AreaForm) Fill(a *models.Area) {
	a.Nombre = f.Nombre
	a.Orden = f.Orden
	a.Activo = f.Activo
}

// SucursalDelUsuario carga la sucursal de la ruta; para un usuario de otra sucursal responde 404.
func SucursalDelUsuario(r *web.Request) (models.Sucursal, *web.Response) {
	sucursal, err := model.FromRoute[models.Sucursal](r, "sucursal")
	if err != nil {
		return sucursal, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(sucursal.ID) {
		return sucursal, web.Abort(http.StatusNotFound)
	}

	return sucursal, nil
}

// AreaDelUsuario carga el área de la ruta, con la misma regla de sucursal.
func AreaDelUsuario(r *web.Request) (models.Area, *web.Response) {
	area, err := model.FromRoute[models.Area](r, "area")
	if err != nil {
		return area, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(area.SucursalID) {
		return area, web.Abort(http.StatusNotFound)
	}

	return area, nil
}

// Plano carga las áreas de una sucursal con sus mesas, en el orden del salón.
func Plano(r *web.Request, sucursalID int64) ([]models.Area, error) {
	return model.Query[models.Area]().
		WhereEq("sucursal_id", sucursalID).
		OrderBy("orden").
		OrderBy("id").
		With("mesas").
		Get(r)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	areas, err := Plano(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}
	sucursalactiva.Recordar(r, sucursal.ID)

	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Mesas/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"areas":      areas,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("area.create")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := ValidarArea(r, sucursal.ID, nil)
	if err != nil {
		return web.Fail(err)
	}

	area := models.Area{SucursalID: sucursal.ID}
	form.Fill(&area)
	if err := model.Create(r, &area); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Área creada")

	return web.RedirectRoute("mesas.index", "sucursal", sucursal.ID)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("area.edit")); err != nil {
		return web.Fail(err)
	}

	area, fail := AreaDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := ValidarArea(r, area.SucursalID, &area)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&area)
	if err := model.Save(r, &area); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Área actualizada")

	return web.RedirectRoute("mesas.index", "sucursal", area.SucursalID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("area.delete")); err != nil {
		return web.Fail(err)
	}

	area, fail := AreaDelUsuario(r)
	if fail != nil {
		return fail
	}

	if err := model.Delete(r, &area); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Área eliminada")

	return web.RedirectRoute("mesas.index", "sucursal", area.SucursalID)
}
