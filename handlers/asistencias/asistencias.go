// Package asistencias registra cuándo entra y sale cada empleado. La primera marca del día es la
// entrada y la segunda, la salida; quien tiene usuario puede marcarse a sí mismo.
package asistencias

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/empleados"
	"app/handlers/reservas"
	"app/handlers/sucursalactiva"
	"app/handlers/turnos"
	"app/models"
	"app/reglas"
)

var hora = reglas.Formato(`^([01]\d|2[0-3]):[0-5]\d$`, "Escribe la hora como 08:30.")

type MarcaForm struct {
	EmpleadoID int64 `json:"empleado_id"`
}

func (f *MarcaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmpleadoID, reglas.Requerido).Label("empleado").Invalid(reglas.NoEsNumero),
	)
}

type CorreccionForm struct {
	Entrada string  `json:"entrada"`
	Salida  *string `json:"salida"`
}

func (f *CorreccionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Entrada, reglas.Requerido, hora).Label("entrada"),
		rule.Field(&f.Salida, hora).Label("salida"),
	)
}

// Marcar registra la entrada del empleado hoy o, si ya entró, su salida.
func Marcar(ctx context.Context, empleado models.Empleado, userID int64) (models.Asistencia, *web.Response, error) {
	if !empleado.Activo {
		return models.Asistencia{}, web.Invalid("empleado_id", "Este empleado está inactivo."), nil
	}
	ahora := models.Ahora().Format("15:04")
	hoy := date.Of(models.Ahora())

	asistencia, err := model.Query[models.Asistencia]().
		WhereEq("empleado_id", empleado.ID).WhereEq("fecha", hoy.String()).First(ctx)
	if db.IsNotFound(err) {
		asistencia = models.Asistencia{
			EmpleadoID: empleado.ID, SucursalID: empleado.SucursalID, UserID: &userID, Fecha: hoy, Entrada: ahora,
		}
		return asistencia, nil, model.Create(ctx, &asistencia)
	}
	if err != nil {
		return asistencia, nil, err
	}
	if asistencia.Salida != nil {
		return asistencia, web.Invalid("empleado_id", fmt.Sprintf("%s ya marcó entrada y salida hoy.", empleado.Nombre)), nil
	}

	if err := model.Update(ctx, &asistencia, db.Values{"salida": ahora}); err != nil {
		return asistencia, nil, err
	}
	asistencia.Salida = &ahora

	return asistencia, nil, nil
}

// MarcarOtro lo comparten la web y la API: alguien con permiso marca a un empleado de la sucursal.
func MarcarOtro(r *web.Request) (models.Asistencia, *web.Response) {
	if err := auth.Authorize(r, models.Can("asistencia.marcar")); err != nil {
		return models.Asistencia{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return models.Asistencia{}, fail
	}

	form, err := r.Validate[MarcaForm]()
	if err != nil {
		return models.Asistencia{}, web.Fail(err)
	}
	empleado, fail, err := empleados.DeLaSucursal(r, form.EmpleadoID, sucursal.ID)
	if err != nil || fail != nil {
		return models.Asistencia{}, falla(fail, err)
	}

	asistencia, fail, err := Marcar(r, empleado, models.CurrentUser(r).ID)
	if err != nil || fail != nil {
		return asistencia, falla(fail, err)
	}

	return asistencia, nil
}

// MarcarPropia marca al empleado unido al usuario que inicia sesión; no pide permiso.
func MarcarPropia(r *web.Request) (models.Asistencia, *web.Response) {
	user := models.CurrentUser(r)
	empleado, err := model.Query[models.Empleado]().WhereEq("user_id", user.ID).First(r)
	if db.IsNotFound(err) {
		return models.Asistencia{}, web.Invalid("empleado_id", "Tu usuario no está unido a ningún empleado.")
	}
	if err != nil {
		return models.Asistencia{}, web.Fail(err)
	}

	asistencia, fail, err := Marcar(r, empleado, user.ID)
	if err != nil || fail != nil {
		return asistencia, falla(fail, err)
	}

	return asistencia, nil
}

// Corregir cambia las horas de una marca (olvidos, errores).
func Corregir(r *web.Request) (models.Asistencia, *web.Response) {
	if err := auth.Authorize(r, models.Can("asistencia.marcar")); err != nil {
		return models.Asistencia{}, web.Fail(err)
	}

	asistencia, err := model.FromRoute[models.Asistencia](r, "asistencia")
	if err != nil {
		return asistencia, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(asistencia.SucursalID) {
		return asistencia, web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[CorreccionForm]()
	if err != nil {
		return asistencia, web.Fail(err)
	}
	salida := form.Salida
	if salida != nil && *salida == "" {
		salida = nil
	}
	if salida != nil && *salida <= form.Entrada {
		return asistencia, web.Invalid("salida", "La salida debe ser después de la entrada.")
	}

	if err := model.Update(r, &asistencia, db.Values{"entrada": form.Entrada, "salida": salida}); err != nil {
		return asistencia, web.Fail(err)
	}

	return asistencia, nil
}

func falla(fail *web.Response, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return fail
}

func DelDia(ctx context.Context, sucursalID int64, fecha date.Date) ([]models.Asistencia, error) {
	return model.Query[models.Asistencia]().
		WhereEq("sucursal_id", sucursalID).WhereEq("fecha", fecha.String()).OrderBy("entrada").Get(ctx)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("asistencia.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "asistencias.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("asistencia.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}
	fecha := reservas.FechaDe(r)

	var (
		asistencias []models.Asistencia
		personal    []models.Empleado
		sucursales  []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			asistencias, err = DelDia(ctx, sucursal.ID, fecha)
			return err
		},
		func(ctx context.Context) (err error) {
			personal, err = empleados.Listado(ctx, sucursal.ID)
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
	puntualidad, err := turnos.Puntualidad(r, sucursal.ID, fecha, personal, asistencias)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Asistencia/Index", inertia.Props{
		"sucursal":    sucursal,
		"sucursales":  sucursales,
		"asistencias": asistencias,
		"empleados":   personal,
		"puntualidad": puntualidad,
		"fecha":       fecha,
		"hoy":         date.Of(models.Ahora()),
	})
}

func mensaje(a models.Asistencia) string {
	if a.Salida != nil {
		return "Salida marcada a las " + *a.Salida
	}

	return "Entrada marcada a las " + a.Entrada
}

func Store(r *web.Request) *web.Response {
	asistencia, fail := MarcarOtro(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", mensaje(asistencia))

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Corregir(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Asistencia corregida")

	return web.Back()
}

// Propia es la marca del propio usuario, desde Inicio.
func Propia(r *web.Request) *web.Response {
	asistencia, fail := MarcarPropia(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", mensaje(asistencia))

	return web.Back()
}
