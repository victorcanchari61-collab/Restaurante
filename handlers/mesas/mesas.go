package mesas

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type MesaForm struct {
	Numero    string `json:"numero"`
	Capacidad int    `json:"capacidad"`
	Forma     string `json:"forma"`

	areaID int64
	actual *models.Mesa
}

func (f *MesaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Numero, reglas.Requerido, reglas.MaxTexto(20),
			model.Unique[models.Mesa]().Where("area_id", f.areaID).Ignore(f.actual).
				Message("Ya existe una mesa con ese número en esta área."),
		).Label("número"),
		rule.Field(&f.Capacidad, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(50)).
			Label("capacidad").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Forma, reglas.Requerido, reglas.Opcion(models.FormasMesa...)).Label("forma"),
	)
}

func (f *MesaForm) Fill(m *models.Mesa) {
	m.Numero = f.Numero
	m.Capacidad = f.Capacidad
	m.Forma = f.Forma
}

// ValidarMesa valida el formulario de una mesa nueva (actual nil) o existente del área.
func ValidarMesa(r *web.Request, areaID int64, actual *models.Mesa) (MesaForm, error) {
	form := MesaForm{areaID: areaID, actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

// UbicarNueva coloca una mesa nueva en el siguiente hueco de una cuadrícula, para que no se apilen.
func UbicarNueva(r *web.Request, mesa *models.Mesa) error {
	n, err := model.Query[models.Mesa]().WhereEq("area_id", mesa.AreaID).Count(r)
	if err != nil {
		return err
	}

	mesa.PosicionX = 30 + int(n%8)*120
	mesa.PosicionY = 30 + int(n/8%4)*130

	return nil
}

// MesaDelUsuario carga la mesa de la ruta con su área; para un usuario de otra sucursal responde 404.
func MesaDelUsuario(r *web.Request) (models.Mesa, *web.Response) {
	mesa, err := model.FromRoute[models.Mesa](r, "mesa")
	if err != nil {
		return mesa, web.Fail(err)
	}

	area, err := model.Query[models.Area]().WhereEq("id", mesa.AreaID).First(r)
	if err != nil {
		return mesa, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(area.SucursalID) {
		return mesa, web.Abort(http.StatusNotFound)
	}
	mesa.Area = &area

	return mesa, nil
}

// CambiarEstado pone la mesa en el estado dado junto con las mesas unidas a ella.
// Al quedar libre, el grupo se deshace: cada mesa vuelve a estar sola.
func CambiarEstado(ctx context.Context, mesaID int64, estado string) error {
	if _, err := model.Query[models.Mesa]().WhereEq("id", mesaID).Update(ctx, db.Values{"estado": estado}); err != nil {
		return err
	}

	valores := db.Values{"estado": estado}
	if estado == models.MesaLibre {
		valores["unida_a"] = nil
	}
	_, err := model.Query[models.Mesa]().WhereEq("unida_a", mesaID).Update(ctx, valores)

	return err
}

// NoUnida responde 422 si la mesa forma parte del grupo de otra: se atiende desde la principal.
func NoUnida(mesa models.Mesa) *web.Response {
	if mesa.UnidaA == nil {
		return nil
	}

	return web.Invalid("mesa", "Esta mesa está unida a otra: atiéndela desde la mesa principal.")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.create")); err != nil {
		return web.Fail(err)
	}

	area, fail := areas.AreaDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := ValidarMesa(r, area.ID, nil)
	if err != nil {
		return web.Fail(err)
	}

	mesa := models.Mesa{AreaID: area.ID, Estado: models.MesaLibre}
	form.Fill(&mesa)
	if err := UbicarNueva(r, &mesa); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &mesa); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Mesa creada")

	return web.RedirectRoute("mesas.index", "sucursal", area.SucursalID)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.edit")); err != nil {
		return web.Fail(err)
	}

	mesa, fail := MesaDelUsuario(r)
	if fail != nil {
		return fail
	}

	form, err := ValidarMesa(r, mesa.AreaID, &mesa)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&mesa)
	if err := model.Save(r, &mesa); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Mesa actualizada")

	return web.RedirectRoute("mesas.index", "sucursal", mesa.Area.SucursalID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.delete")); err != nil {
		return web.Fail(err)
	}

	mesa, fail := MesaDelUsuario(r)
	if fail != nil {
		return fail
	}

	if err := model.Delete(r, &mesa); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Mesa eliminada")

	return web.RedirectRoute("mesas.index", "sucursal", mesa.Area.SucursalID)
}

// Index abre el plano de la sucursal del usuario, o de la primera sucursal activa.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mesa.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "mesas.index")
}
