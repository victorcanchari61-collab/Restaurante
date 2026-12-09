// Package empleados es la ficha del personal de cada sucursal: quién es, qué hace, cuánto gana y
// cada cuánto se le paga. Si usa el sistema, se une a su usuario.
package empleados

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type EmpleadoForm struct {
	TipoDoc     string          `json:"tipo_doc"`
	NumDoc      *string         `json:"num_doc"`
	Nombre      string          `json:"nombre"`
	Cargo       string          `json:"cargo"`
	Telefono    *string         `json:"telefono"`
	Ingreso     *date.Date      `json:"ingreso"`
	Sueldo      numeric.Decimal `json:"sueldo"`
	PeriodoPago string          `json:"periodo_pago"`
	UserID      *int64          `json:"user_id"`
	Nota        *string         `json:"nota"`
	Activo      bool            `json:"activo"`

	actual *models.Empleado
}

func (f *EmpleadoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TipoDoc, reglas.Requerido, reglas.Opcion("dni", "ce", "otro")).Label("tipo de documento"),
		rule.Field(&f.NumDoc,
			rule.When(f.TipoDoc != "otro", reglas.Requerido),
			rule.When(f.TipoDoc == "dni", reglas.Formato(`^\d{8}$`, "El DNI tiene 8 dígitos.")),
			rule.When(f.TipoDoc == "ce", reglas.Formato(`^[A-Za-z0-9]{6,12}$`, "El carné de extranjería tiene de 6 a 12 caracteres.")),
			reglas.MaxTexto(15),
			model.Unique[models.Empleado]().Ignore(f.actual).Message("Ya hay un empleado con ese documento."),
		).Label("número de documento"),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150)).Label("nombre"),
		rule.Field(&f.Cargo, reglas.Requerido, reglas.Opcion(models.CargosEmpleado...)).Label("cargo"),
		rule.Field(&f.Telefono, reglas.MaxTexto(30)).Label("teléfono"),
		rule.Field(&f.Ingreso).Label("fecha de ingreso").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Sueldo, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(999999)).
			Label("sueldo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.PeriodoPago, reglas.Requerido, reglas.Opcion(models.PeriodosPago...)).Label("periodo de pago"),
		rule.Field(&f.UserID,
			model.Exists[models.User]().Message("Ese usuario no existe."),
			model.Unique[models.Empleado]().Ignore(f.actual).Message("Ese usuario ya es de otro empleado."),
		).Label("usuario").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

func (f *EmpleadoForm) Fill(e *models.Empleado) {
	e.TipoDoc = f.TipoDoc
	e.NumDoc = activos.Limpio(f.NumDoc)
	if e.NumDoc != nil {
		n := strings.ToUpper(*e.NumDoc)
		e.NumDoc = &n
	}
	e.Nombre = strings.TrimSpace(f.Nombre)
	e.Cargo = f.Cargo
	e.Telefono = activos.Limpio(f.Telefono)
	e.Ingreso = date.Of(models.Ahora())
	if f.Ingreso != nil {
		e.Ingreso = *f.Ingreso
	}
	e.Sueldo = f.Sueldo.Round(2)
	e.PeriodoPago = f.PeriodoPago
	e.UserID = f.UserID
	e.Nota = activos.Limpio(f.Nota)
	e.Activo = f.Activo
}

// DelUsuario trae el empleado de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Empleado, *web.Response) {
	empleado, err := model.FromRoute[models.Empleado](r, "empleado")
	if err != nil {
		return empleado, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(empleado.SucursalID) {
		return empleado, web.Abort(http.StatusNotFound)
	}

	return empleado, nil
}

// DeLaSucursal trae un empleado de esa sucursal, o un 422 en empleado_id.
func DeLaSucursal(ctx context.Context, id, sucursalID int64) (models.Empleado, *web.Response, error) {
	empleado, err := model.Query[models.Empleado]().WhereEq("id", id).WhereEq("sucursal_id", sucursalID).First(ctx)
	if db.IsNotFound(err) {
		return empleado, web.Invalid("empleado_id", "Ese empleado no es de esta sucursal."), nil
	}

	return empleado, nil, err
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Empleado, error) {
	return model.Query[models.Empleado]().WhereEq("sucursal_id", sucursalID).With("user").OrderBy("nombre").Get(ctx)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Empleado, *web.Response) {
	var empleado models.Empleado
	if err := auth.Authorize(r, models.Can("empleado.create")); err != nil {
		return empleado, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return empleado, fail
	}

	var form EmpleadoForm
	if err := r.ValidateInto(&form); err != nil {
		return empleado, web.Fail(err)
	}

	empleado.SucursalID = sucursal.ID
	form.Fill(&empleado)
	if err := model.Create(r, &empleado); err != nil {
		return empleado, web.Fail(err)
	}

	return empleado, nil
}

func Actualizar(r *web.Request) (models.Empleado, *web.Response) {
	if err := auth.Authorize(r, models.Can("empleado.edit")); err != nil {
		return models.Empleado{}, web.Fail(err)
	}

	empleado, fail := DelUsuario(r)
	if fail != nil {
		return empleado, fail
	}

	form := EmpleadoForm{actual: &empleado}
	if err := r.ValidateInto(&form); err != nil {
		return empleado, web.Fail(err)
	}

	form.Fill(&empleado)
	if err := model.Save(r, &empleado); err != nil {
		return empleado, web.Fail(err)
	}

	return empleado, nil
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("empleado.delete")); err != nil {
		return web.Fail(err)
	}

	empleado, fail := DelUsuario(r)
	if fail != nil {
		return fail
	}

	pagado, err := model.Query[models.EmpleadoPago]().WhereEq("empleado_id", empleado.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if pagado {
		return web.Invalid("empleado", "Este empleado tiene pagos registrados; desactívalo en vez de eliminarlo.")
	}

	if err := model.Delete(r, &empleado); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("empleado.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "empleados.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("empleado.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		empleados  []models.Empleado
		sucursales []models.Sucursal
		usuarios   []models.User
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			empleados, err = Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			usuarios, err = model.Query[models.User]().
				WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
					return q.WhereEq("sucursal_id", sucursal.ID).OrWhere("sucursal_id", "=", nil)
				}).
				OrderBy("name").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	opciones := make([]map[string]any, 0, len(usuarios))
	for _, u := range usuarios {
		opciones = append(opciones, map[string]any{"id": u.ID, "name": u.Name, "email": u.Email})
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Empleados/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"empleados":  empleados,
		"usuarios":   opciones,
		"cargos":     models.CargosEmpleado,
		"periodos":   models.PeriodosPago,
		"hoy":        date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Empleado registrado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Empleado actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Empleado eliminado")

	return web.Back()
}
