// Package mantenimientoplanes programa el mantenimiento de los bienes: qué tarea se les hace, cada
// cuánto y cuándo toca la próxima vez.
package mantenimientoplanes

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/areas"
	"app/models"
	"app/reglas"
)

type PlanForm struct {
	ActivoID      int64            `json:"activo_id"`
	Tarea         string           `json:"tarea"`
	Cada          int              `json:"cada"`
	Unidad        string           `json:"unidad"`
	Desde         *date.Date       `json:"desde"`
	ResponsableID *int64           `json:"responsable_id"`
	ProveedorID   *int64           `json:"proveedor_id"`
	CostoEstimado *numeric.Decimal `json:"costo_estimado"`
	Activo        *bool            `json:"activo"`

	actual *models.MantenimientoPlan
}

func (f *PlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ActivoID, rule.When(f.actual == nil, reglas.Requerido)).Label("bien").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Tarea, reglas.Requerido, reglas.MaxTexto(150)).Label("tarea"),
		rule.Field(&f.Cada, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(999)).
			Label("frecuencia").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Unidad, reglas.Requerido, reglas.Opcion(models.UnidadesFrecuencia...)).Label("unidad"),
		rule.Field(&f.Desde).Label("desde").Invalid("Escribe una fecha válida."),
		rule.Field(&f.ResponsableID, model.Exists[models.User]().Message("Ese usuario no existe.")).
			Label("responsable").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ProveedorID, model.Exists[models.Proveedor]().Message("Ese proveedor no existe.")).
			Label("proveedor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.CostoEstimado, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("costo estimado").Invalid(reglas.NoEsNumero),
	)
}

// Fill pasa el formulario al plan y vuelve a calcular su próxima fecha.
func (f *PlanForm) Fill(p *models.MantenimientoPlan) {
	p.Tarea = strings.TrimSpace(f.Tarea)
	p.Cada = f.Cada
	p.Unidad = f.Unidad
	if f.Desde != nil {
		p.Desde = *f.Desde
	}
	if p.Desde.IsZero() {
		p.Desde = date.Of(models.Ahora())
	}
	p.ResponsableID = f.ResponsableID
	p.ProveedorID = f.ProveedorID
	p.CostoEstimado = nil
	if f.CostoEstimado != nil {
		costo := f.CostoEstimado.Round(2)
		p.CostoEstimado = &costo
	}
	if f.Activo != nil {
		p.Activo = *f.Activo
	}
	p.ProximaEn = p.Siguiente()
}

// BienDeLaSucursal trae el bien si es de esa sucursal y no está de baja; si no, el 422 en campo.
func BienDeLaSucursal(ctx context.Context, activoID, sucursalID int64, campo string) (models.Activo, *web.Response) {
	bienes, err := model.Query[models.Activo]().WhereEq("id", activoID).WhereEq("sucursal_id", sucursalID).Limit(1).Get(ctx)
	if err != nil {
		return models.Activo{}, web.Fail(err)
	}
	if len(bienes) == 0 {
		return models.Activo{}, web.Invalid(campo, "Ese bien no es de esta sucursal.")
	}
	if bienes[0].Estado == models.ActivoBaja {
		return bienes[0], web.Invalid(campo, "Ese bien ya fue dado de baja.")
	}

	return bienes[0], nil
}

// DelUsuario trae el plan de la ruta, con su bien, si el bien es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.MantenimientoPlan, *web.Response) {
	plan, err := model.Query[models.MantenimientoPlan]().With("bien").FromRoute(r, "plan")
	if err != nil {
		return plan, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(plan.Bien.SucursalID) {
		return plan, web.Abort(http.StatusNotFound)
	}

	return plan, nil
}

// Planes son los de los bienes vigentes de la sucursal: los activos primero, el que toca antes
// arriba.
func Planes(ctx context.Context, sucursalID int64) ([]models.MantenimientoPlan, error) {
	return model.Query[models.MantenimientoPlan]().
		WhereRaw("activo_id in (select id from activos where sucursal_id = ? and estado <> ?)", sucursalID, models.ActivoBaja).
		With("bien", "responsable", "proveedor").
		OrderByDesc("activo").OrderBy("proxima_en").OrderBy("id").
		Get(ctx)
}

// Listado autoriza y trae los planes de la sucursal de la ruta; lo usa la API.
func Listado(r *web.Request) ([]models.MantenimientoPlan, *web.Response) {
	if err := auth.Authorize(r, models.Can("mantenimiento.list")); err != nil {
		return nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return nil, fail
	}
	planes, err := Planes(r, sucursal.ID)
	if err != nil {
		return nil, web.Fail(err)
	}

	return planes, nil
}

// Detalle trae el plan de la ruta con lo que se hizo por él; lo usa la API.
func Detalle(r *web.Request) (models.MantenimientoPlan, *web.Response) {
	if err := auth.Authorize(r, models.Can("mantenimiento.list")); err != nil {
		return models.MantenimientoPlan{}, web.Fail(err)
	}

	plan, fail := DelUsuario(r)
	if fail != nil {
		return plan, fail
	}
	if err := model.Load(r, &plan, "responsable", "proveedor", "mantenimientos.user"); err != nil {
		return plan, web.Fail(err)
	}

	return plan, nil
}

// Crear lo comparten la web y la API.
func Crear(r *web.Request) (models.MantenimientoPlan, *web.Response) {
	plan := models.MantenimientoPlan{Activo: true}
	if err := auth.Authorize(r, models.Can("mantenimiento.create")); err != nil {
		return plan, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return plan, fail
	}

	form := PlanForm{}
	if err := r.ValidateInto(&form); err != nil {
		return plan, web.Fail(err)
	}
	bien, fail := BienDeLaSucursal(r, form.ActivoID, sucursal.ID, "activo_id")
	if fail != nil {
		return plan, fail
	}
	if fail := catalogo.Proveedores.Revisar(r, sucursal.ID, form.ProveedorID, "proveedor_id"); fail != nil {
		return plan, fail
	}

	plan.ActivoID = bien.ID
	form.Fill(&plan)
	if err := model.Create(r, &plan); err != nil {
		return plan, web.Fail(err)
	}

	return plan, nil
}

// Actualizar cambia la tarea o su frecuencia y vuelve a calcular la próxima fecha; el bien no
// cambia.
func Actualizar(r *web.Request) (models.MantenimientoPlan, *web.Response) {
	if err := auth.Authorize(r, models.Can("mantenimiento.edit")); err != nil {
		return models.MantenimientoPlan{}, web.Fail(err)
	}

	plan, fail := DelUsuario(r)
	if fail != nil {
		return plan, fail
	}
	if plan.Bien.Estado == models.ActivoBaja {
		return plan, web.Invalid("tarea", "Este bien ya fue dado de baja.")
	}

	form := PlanForm{actual: &plan}
	if err := r.ValidateInto(&form); err != nil {
		return plan, web.Fail(err)
	}
	// El proveedor que el plan ya tenía se conserva aunque la sucursal haya dejado de usarlo.
	if form.ProveedorID != nil && (plan.ProveedorID == nil || *plan.ProveedorID != *form.ProveedorID) {
		if fail := catalogo.Proveedores.Revisar(r, plan.Bien.SucursalID, form.ProveedorID, "proveedor_id"); fail != nil {
			return plan, fail
		}
	}

	form.Fill(&plan)
	if err := model.Save(r, &plan); err != nil {
		return plan, web.Fail(err)
	}

	return plan, nil
}

// Eliminar borra un plan creado por error; uno que ya se cumplió alguna vez se desactiva.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mantenimiento.delete")); err != nil {
		return web.Fail(err)
	}

	plan, fail := DelUsuario(r)
	if fail != nil {
		return fail
	}
	usado, err := model.Query[models.Mantenimiento]().WhereEq("plan_id", plan.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usado {
		return web.Invalid("plan", "Este plan ya tiene mantenimientos registrados: desactívalo en vez de borrarlo.")
	}

	if err := model.Delete(r, &plan); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Plan de mantenimiento creado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Plan de mantenimiento actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Plan de mantenimiento eliminado")

	return web.Back()
}
