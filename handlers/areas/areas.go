package areas

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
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
	// Un salón privado se reserva entero; capacidad es su aforo.
	Privado       bool             `json:"privado"`
	Capacidad     *int             `json:"capacidad"`
	Alquiler      *numeric.Decimal `json:"alquiler"`
	ConsumoMinimo *numeric.Decimal `json:"consumo_minimo"`
	PadreID       *int64           `json:"padre_id"`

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
		rule.Field(&f.Capacidad, rule.When(f.Privado, reglas.Requerido), reglas.MinNumero(1), reglas.MaxNumero(1000)).
			Label("capacidad").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Alquiler, reglas.MinNumero(0), reglas.MaxNumero(9999999)).Label("alquiler").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ConsumoMinimo, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("consumo mínimo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.PadreID).Label("dentro de").Invalid(reglas.NoEsNumero),
	)
}

// ValidarArea valida el formulario de un área nueva (actual nil) o existente de la sucursal; el
// *web.Response es un 422 de lo que depende de la base (el área que la agrupa).
func ValidarArea(r *web.Request, sucursalID int64, actual *models.Area) (AreaForm, *web.Response) {
	form := AreaForm{sucursalID: sucursalID, actual: actual}
	if err := r.ValidateInto(&form); err != nil {
		return form, web.Fail(err)
	}
	fail, err := form.revisarPadre(r)
	if err != nil {
		return form, web.Fail(err)
	}

	return form, fail
}

// revisarPadre: el área que agrupa es otra de la misma sucursal y no está a su vez dentro de otra
// (un solo nivel: "Piso 2" › "Salón 1").
func (f *AreaForm) revisarPadre(ctx context.Context) (*web.Response, error) {
	if f.PadreID == nil {
		return nil, nil
	}
	if f.actual != nil && *f.PadreID == f.actual.ID {
		return web.Invalid("padre_id", "Un área no puede estar dentro de sí misma."), nil
	}
	padre, err := model.Query[models.Area]().WhereEq("id", *f.PadreID).WhereEq("sucursal_id", f.sucursalID).First(ctx)
	if db.IsNotFound(err) {
		return web.Invalid("padre_id", "Esa área no es de esta sucursal."), nil
	}
	if err != nil {
		return nil, err
	}
	if padre.PadreID != nil {
		return web.Invalid("padre_id", "Esa área ya está dentro de otra; elige la de arriba."), nil
	}
	if f.actual != nil {
		tieneHijas, err := model.Query[models.Area]().WhereEq("padre_id", f.actual.ID).Exists(ctx)
		if err != nil {
			return nil, err
		}
		if tieneHijas {
			return web.Invalid("padre_id", "Esta área agrupa a otras; no puede estar dentro de otra."), nil
		}
	}

	return nil, nil
}

func (f *AreaForm) Fill(a *models.Area) {
	a.Nombre = f.Nombre
	a.Orden = f.Orden
	a.Activo = f.Activo
	a.PadreID = f.PadreID
	a.Privado = f.Privado
	a.Capacidad, a.Alquiler, a.ConsumoMinimo = nil, nil, nil
	if f.Privado {
		a.Capacidad = f.Capacidad
		a.Alquiler = conMonto(f.Alquiler)
		a.ConsumoMinimo = conMonto(f.ConsumoMinimo)
	}
}

// conMonto deja nil un monto vacío o en cero.
func conMonto(m *numeric.Decimal) *numeric.Decimal {
	if m == nil || m.Sign() <= 0 {
		return nil
	}
	r := m.Round(2)

	return &r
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
		With("mesas", "padre").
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

	form, fail := ValidarArea(r, sucursal.ID, nil)
	if fail != nil {
		return fail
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

	form, fail := ValidarArea(r, area.SucursalID, &area)
	if fail != nil {
		return fail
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
