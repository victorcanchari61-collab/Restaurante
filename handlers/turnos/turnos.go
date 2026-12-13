// Package turnos arma el horario del personal de cada sucursal: sus turnos (Mañana 07:00–15:00),
// cuánta gente de cada cargo necesita cada uno y, semana a semana, qué turno o descanso le toca a
// cada empleado. La asistencia se compara contra ese horario.
package turnos

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/empleados"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

var hora = reglas.Formato(`^([01]\d|2[0-3]):[0-5]\d$`, "Escribe la hora como 07:00.")

type TurnoForm struct {
	Nombre     string `json:"nombre"`
	Inicio     string `json:"inicio"`
	Fin        string `json:"fin"`
	Tolerancia int    `json:"tolerancia"`
	Activo     bool   `json:"activo"`

	sucursalID int64
	actual     *models.Turno
}

func (f *TurnoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(50),
			model.Unique[models.Turno]().Where("sucursal_id", f.sucursalID).Ignore(f.actual).
				Message("Ya hay un turno con ese nombre en esta sucursal."),
		).Label("nombre"),
		rule.Field(&f.Inicio, reglas.Requerido, hora).Label("inicio"),
		rule.Field(&f.Fin, reglas.Requerido, hora).Label("fin"),
		rule.Field(&f.Tolerancia, reglas.MinNumero(0), reglas.MaxNumero(120)).Label("tolerancia").Invalid(reglas.NoEsNumero),
	)
}

func (f *TurnoForm) Fill(t *models.Turno) {
	t.Nombre = strings.TrimSpace(f.Nombre)
	t.Inicio = f.Inicio
	t.Fin = f.Fin
	t.Tolerancia = f.Tolerancia
	t.Activo = f.Activo
}

// DelUsuario trae el turno de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Turno, *web.Response) {
	turno, err := model.FromRoute[models.Turno](r, "turno")
	if err != nil {
		return turno, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(turno.SucursalID) {
		return turno, web.Abort(http.StatusNotFound)
	}

	return turno, nil
}

// Listado son los turnos de la sucursal con su cobertura, por hora de inicio.
func Listado(ctx context.Context, sucursalID int64) ([]models.Turno, error) {
	return model.Query[models.Turno]().WhereEq("sucursal_id", sucursalID).
		With("coberturas").OrderBy("inicio").OrderBy("nombre").Get(ctx)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Turno, *web.Response) {
	var turno models.Turno
	if err := auth.Authorize(r, models.Can("turno.create")); err != nil {
		return turno, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return turno, fail
	}

	form := TurnoForm{sucursalID: sucursal.ID}
	if fail := validar(r, &form); fail != nil {
		return turno, fail
	}

	turno.SucursalID = sucursal.ID
	form.Fill(&turno)
	if err := model.Create(r, &turno); err != nil {
		return turno, web.Fail(err)
	}

	return turno, nil
}

func Actualizar(r *web.Request) (models.Turno, *web.Response) {
	if err := auth.Authorize(r, models.Can("turno.edit")); err != nil {
		return models.Turno{}, web.Fail(err)
	}

	turno, fail := DelUsuario(r)
	if fail != nil {
		return turno, fail
	}

	form := TurnoForm{sucursalID: turno.SucursalID, actual: &turno}
	if fail := validar(r, &form); fail != nil {
		return turno, fail
	}

	form.Fill(&turno)
	if err := model.Save(r, &turno); err != nil {
		return turno, web.Fail(err)
	}
	if err := model.Load(r, &turno, "coberturas"); err != nil {
		return turno, web.Fail(err)
	}

	return turno, nil
}

func validar(r *web.Request, form *TurnoForm) *web.Response {
	if err := r.ValidateInto(form); err != nil {
		return web.Fail(err)
	}
	if form.Inicio == form.Fin {
		return web.Invalid("fin", "El turno debe terminar a otra hora que la de inicio.")
	}

	return nil
}

// Eliminar borra un turno que nunca se asignó; uno ya usado en horarios se desactiva.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("turno.delete")); err != nil {
		return web.Fail(err)
	}

	turno, fail := DelUsuario(r)
	if fail != nil {
		return fail
	}

	usado, err := model.Query[models.TurnoAsignacion]().WhereEq("turno_id", turno.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usado {
		return web.Invalid("turno", "Este turno ya está en el horario; desactívalo en vez de eliminarlo.")
	}

	if err := model.Delete(r, &turno); err != nil {
		return web.Fail(err)
	}

	return nil
}

// Semana es el horario de una semana (de lunes a domingo) y los turnos que no llegan a su cobertura.
type Semana struct {
	Desde        date.Date                `json:"desde"`
	Hasta        date.Date                `json:"hasta"`
	Asignaciones []models.TurnoAsignacion `json:"asignaciones"`
	Faltantes    []Faltante               `json:"faltantes"`
}

// Faltante es un turno de un día al que le falta gente de un cargo.
type Faltante struct {
	Fecha     date.Date `json:"fecha"`
	TurnoID   int64     `json:"turno_id"`
	Turno     string    `json:"turno"`
	Cargo     string    `json:"cargo"`
	Minimo    int       `json:"minimo"`
	Asignados int       `json:"asignados"`
}

// SemanaDe es el lunes de la semana pedida (?semana=AAAA-MM-DD, cualquier día); por defecto, esta.
func SemanaDe(r *web.Request) date.Date {
	var filtro struct {
		Semana string `json:"semana"`
	}
	_ = r.QueryInto(&filtro)
	if d, err := date.Parse(filtro.Semana); err == nil {
		return models.Lunes(d)
	}

	return models.Lunes(date.Of(models.Ahora()))
}

// DeLaSemana trae el horario de la sucursal en la semana que empieza ese lunes.
func DeLaSemana(ctx context.Context, sucursalID int64, lunes date.Date) (Semana, error) {
	semana := Semana{Desde: lunes, Hasta: lunes.AddDays(6)}

	var (
		turnos    []models.Turno
		personal  []models.Empleado
		asignadas []models.TurnoAsignacion
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			turnos, err = Listado(ctx, sucursalID)
			return err
		},
		func(ctx context.Context) (err error) {
			personal, err = model.Query[models.Empleado]().WhereEq("sucursal_id", sucursalID).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			asignadas, err = model.Query[models.TurnoAsignacion]().WhereEq("sucursal_id", sucursalID).
				WhereGe("fecha", semana.Desde.String()).WhereLe("fecha", semana.Hasta.String()).
				OrderBy("fecha").OrderBy("empleado_id").Get(ctx)
			return err
		},
	)
	if err != nil {
		return semana, err
	}

	semana.Asignaciones = asignadas
	semana.Faltantes = faltantes(semana, turnos, personal)

	return semana, nil
}

// faltantes compara, día por día, cuántos de cada cargo tiene cada turno activo con su cobertura.
func faltantes(semana Semana, turnos []models.Turno, personal []models.Empleado) []Faltante {
	cargos := map[int64]string{}
	for _, e := range personal {
		cargos[e.ID] = e.Cargo
	}
	type clave struct {
		fecha date.Date
		turno int64
		cargo string
	}
	asignados := map[clave]int{}
	for _, a := range semana.Asignaciones {
		if a.TurnoID != nil {
			asignados[clave{a.Fecha, *a.TurnoID, cargos[a.EmpleadoID]}]++
		}
	}

	lista := []Faltante{}
	for fecha := semana.Desde; !fecha.After(semana.Hasta); fecha = fecha.AddDays(1) {
		for _, t := range turnos {
			if !t.Activo {
				continue
			}
			requeridos := Requeridos(t.Coberturas, models.DiaSemana(fecha))
			for _, cargo := range models.CargosEmpleado {
				minimo := requeridos[cargo]
				hay := asignados[clave{fecha, t.ID, cargo}]
				if hay < minimo {
					lista = append(lista, Faltante{fecha, t.ID, t.Nombre, cargo, minimo, hay})
				}
			}
		}
	}

	return lista
}

// Requeridos es cuántos de cada cargo necesita el turno ese día de la semana: lo del día manda sobre
// lo de todos los días.
func Requeridos(coberturas []models.TurnoCobertura, dia int) map[string]int {
	requeridos := map[string]int{}
	for _, c := range coberturas {
		if c.Dia == 0 {
			requeridos[c.Cargo] = c.Minimo
		}
	}
	for _, c := range coberturas {
		if c.Dia == dia {
			requeridos[c.Cargo] = c.Minimo
		}
	}

	return requeridos
}

// Puntualidad dice cómo cumplió cada empleado su turno de ese día, con sus marcas de asistencia.
func Puntualidad(ctx context.Context, sucursalID int64, fecha date.Date, personal []models.Empleado, marcas []models.Asistencia) ([]models.Puntualidad, error) {
	asignadas, err := model.Query[models.TurnoAsignacion]().WhereEq("sucursal_id", sucursalID).
		WhereEq("fecha", fecha.String()).With("turno").Get(ctx)
	if err != nil {
		return nil, err
	}
	porEmpleado := map[int64]*models.TurnoAsignacion{}
	for i := range asignadas {
		porEmpleado[asignadas[i].EmpleadoID] = &asignadas[i]
	}
	marcaDe := map[int64]*models.Asistencia{}
	for i := range marcas {
		marcaDe[marcas[i].EmpleadoID] = &marcas[i]
	}

	ahora := models.Ahora()
	lista := make([]models.Puntualidad, 0, len(personal))
	for _, e := range personal {
		lista = append(lista, models.Puntual(e.ID, porEmpleado[e.ID], marcaDe[e.ID], fecha, ahora))
	}

	return lista, nil
}

// Cumplimiento cuenta los turnos asignados de una sucursal en un periodo y cuántos terminaron en
// falta o tardanza.
type Cumplimiento struct {
	Turnos    int `json:"turnos"`
	Faltas    int `json:"faltas"`
	Tardanzas int `json:"tardanzas"`
}

// PorSucursal compara, como Puntualidad, cada turno asignado entre esas fechas (inclusive) con la
// marca del empleado ese día, en cada una de esas sucursales; ahora decide si un turno sin marca
// ya es falta.
func PorSucursal(ctx context.Context, ids []int64, desde, hasta string, ahora time.Time) (map[int64]Cumplimiento, error) {
	var (
		asignadas []models.TurnoAsignacion
		marcas    []models.Asistencia
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			asignadas, err = model.Query[models.TurnoAsignacion]().WhereIn("sucursal_id", ids).
				WhereGe("fecha", desde).WhereLe("fecha", hasta).WhereNotNull("turno_id").With("turno").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			marcas, err = model.Query[models.Asistencia]().WhereIn("sucursal_id", ids).
				WhereGe("fecha", desde).WhereLe("fecha", hasta).Get(ctx)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	type clave struct {
		empleado int64
		fecha    date.Date
	}
	marcaDe := map[clave]*models.Asistencia{}
	for i := range marcas {
		marcaDe[clave{marcas[i].EmpleadoID, marcas[i].Fecha}] = &marcas[i]
	}
	cumplimientos := map[int64]Cumplimiento{}
	for i, a := range asignadas {
		c := cumplimientos[a.SucursalID]
		c.Turnos++
		switch models.Puntual(a.EmpleadoID, &asignadas[i], marcaDe[clave{a.EmpleadoID, a.Fecha}], a.Fecha, ahora).Estado {
		case models.AsistenciaFalta:
			c.Faltas++
		case models.AsistenciaTardanza:
			c.Tardanzas++
		}
		cumplimientos[a.SucursalID] = c
	}

	return cumplimientos, nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("turno.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "turnos.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("turno.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		semana     Semana
		turnos     []models.Turno
		personal   []models.Empleado
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			semana, err = DeLaSemana(ctx, sucursal.ID, SemanaDe(r))
			return err
		},
		func(ctx context.Context) (err error) {
			turnos, err = Listado(ctx, sucursal.ID)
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

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Turnos/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"semana":     semana,
		"turnos":     turnos,
		"empleados":  personal,
		"cargos":     models.CargosEmpleado,
		"hoy":        date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Turno creado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Turno actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Turno eliminado")

	return web.Back()
}
