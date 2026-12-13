// Package turnoasignaciones llena el horario semanal: a cada empleado, un día, un turno o descanso.
package turnoasignaciones

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/turnos"
	"app/models"
	"app/reglas"
)

// Celda es lo que le toca a un empleado un día: con turno_id, ese turno; sin turno y con descanso,
// descanso; sin nada, se borra lo que había.
type Celda struct {
	EmpleadoID int64      `json:"empleado_id"`
	Fecha      *date.Date `json:"fecha"`
	TurnoID    *int64     `json:"turno_id"`
	Descanso   bool       `json:"descanso"`
}

func (c *Celda) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.EmpleadoID, reglas.Requerido).Label("empleado").Invalid(reglas.NoEsNumero),
		rule.Field(&c.Fecha, reglas.Requerido).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&c.TurnoID).Label("turno").Invalid(reglas.NoEsNumero),
	)
}

type HorarioForm struct {
	Asignaciones []Celda `json:"asignaciones"`
}

func (f *HorarioForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Asignaciones, reglas.Requerido, rule.Max(500).Message("Guarda como máximo :max celdas a la vez.")).
			Label("asignaciones"),
	)
}

// Guardar lo comparten la web y la API; devuelve la semana de la primera celda ya actualizada.
func Guardar(r *web.Request) (turnos.Semana, *web.Response) {
	if err := auth.Authorize(r, models.Can("turno.asignar")); err != nil {
		return turnos.Semana{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return turnos.Semana{}, fail
	}

	form, err := r.Validate[HorarioForm]()
	if err != nil {
		return turnos.Semana{}, web.Fail(err)
	}
	if fail := revisar(r, sucursal.ID, form.Asignaciones); fail != nil {
		return turnos.Semana{}, fail
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, c := range form.Asignaciones {
			if err := asignar(ctx, sucursal.ID, c); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return turnos.Semana{}, web.Fail(err)
	}

	semana, err := turnos.DeLaSemana(r, sucursal.ID, models.Lunes(*form.Asignaciones[0].Fecha))
	if err != nil {
		return semana, web.Fail(err)
	}

	return semana, nil
}

// revisar: los empleados y turnos deben ser de la sucursal; a un empleado inactivo no se le da turno
// ni se le asigna un turno desactivado.
func revisar(ctx context.Context, sucursalID int64, celdas []Celda) *web.Response {
	personal, err := model.Query[models.Empleado]().WhereEq("sucursal_id", sucursalID).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	empleados := map[int64]models.Empleado{}
	for _, e := range personal {
		empleados[e.ID] = e
	}
	lista, err := model.Query[models.Turno]().WhereEq("sucursal_id", sucursalID).Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	turnosDe := map[int64]models.Turno{}
	for _, t := range lista {
		turnosDe[t.ID] = t
	}

	for i, c := range celdas {
		campo := fmt.Sprintf("asignaciones.%d.", i)
		empleado, ok := empleados[c.EmpleadoID]
		if !ok {
			return web.Invalid(campo+"empleado_id", "Ese empleado no es de esta sucursal.")
		}
		if c.TurnoID == nil {
			continue
		}
		turno, ok := turnosDe[*c.TurnoID]
		switch {
		case !ok:
			return web.Invalid(campo+"turno_id", "Ese turno no es de esta sucursal.")
		case !turno.Activo:
			return web.Invalid(campo+"turno_id", "El turno "+turno.Nombre+" está desactivado.")
		case !empleado.Activo:
			return web.Invalid(campo+"empleado_id", empleado.Nombre+" está inactivo.")
		}
	}

	return nil
}

// asignar deja la celda como dice el formulario: un turno, descanso o vacía.
func asignar(ctx context.Context, sucursalID int64, c Celda) error {
	_, err := db.Table("turno_asignaciones").WhereEq("empleado_id", c.EmpleadoID).WhereEq("fecha", c.Fecha.String()).Delete(ctx)
	if err != nil || (c.TurnoID == nil && !c.Descanso) {
		return err
	}

	asignacion := models.TurnoAsignacion{SucursalID: sucursalID, EmpleadoID: c.EmpleadoID, Fecha: *c.Fecha, TurnoID: c.TurnoID}

	return model.Create(ctx, &asignacion)
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Horario guardado")

	return web.Back()
}
