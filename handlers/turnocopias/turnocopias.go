// Package turnocopias copia el horario de la semana anterior a la semana pedida. Solo llena las
// celdas vacías: lo que ya se asignó en la semana no se toca.
package turnocopias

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

type CopiaForm struct {
	// Cualquier día de la semana a la que se copia.
	Semana *date.Date `json:"semana"`
}

func (f *CopiaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Semana, reglas.Requerido).Label("semana").Invalid("Escribe una fecha válida."),
	)
}

// Copiar lo comparten la web y la API: devuelve la semana copiada y cuántas celdas llenó.
func Copiar(r *web.Request) (turnos.Semana, int, *web.Response) {
	if err := auth.Authorize(r, models.Can("turno.asignar")); err != nil {
		return turnos.Semana{}, 0, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return turnos.Semana{}, 0, fail
	}

	form, err := r.Validate[CopiaForm]()
	if err != nil {
		return turnos.Semana{}, 0, web.Fail(err)
	}
	lunes := models.Lunes(*form.Semana)

	anterior, err := turnos.DeLaSemana(r, sucursal.ID, lunes.AddDays(-7))
	if err != nil {
		return turnos.Semana{}, 0, web.Fail(err)
	}
	if len(anterior.Asignaciones) == 0 {
		return turnos.Semana{}, 0, web.Invalid("semana", "La semana anterior no tiene horario que copiar.")
	}

	var copiadas int
	err = db.Transaction(r, func(ctx context.Context) (err error) {
		copiadas, err = copiar(ctx, sucursal.ID, anterior.Asignaciones)
		return err
	})
	if err != nil {
		return turnos.Semana{}, 0, web.Fail(err)
	}

	semana, err := turnos.DeLaSemana(r, sucursal.ID, lunes)
	if err != nil {
		return semana, 0, web.Fail(err)
	}

	return semana, copiadas, nil
}

// copiar pasa cada asignación siete días adelante si esa celda está vacía, el empleado sigue activo
// y su turno no se desactivó.
func copiar(ctx context.Context, sucursalID int64, origen []models.TurnoAsignacion) (int, error) {
	activos, err := model.Query[models.Empleado]().WhereEq("sucursal_id", sucursalID).WhereEq("activo", true).
		Pluck[int64](ctx, "id")
	if err != nil {
		return 0, err
	}
	vigentes, err := model.Query[models.Turno]().WhereEq("sucursal_id", sucursalID).WhereEq("activo", true).
		Pluck[int64](ctx, "id")
	if err != nil {
		return 0, err
	}
	empleadoActivo, turnoVigente := conjunto(activos), conjunto(vigentes)

	filas := []db.Values{}
	ahora := date.Now(ctx)
	for _, a := range origen {
		if !empleadoActivo[a.EmpleadoID] || (a.TurnoID != nil && !turnoVigente[*a.TurnoID]) {
			continue
		}
		filas = append(filas, db.Values{
			"sucursal_id": sucursalID, "empleado_id": a.EmpleadoID, "fecha": a.Fecha.AddDays(7),
			"turno_id": a.TurnoID, "created_at": ahora, "updated_at": ahora,
		})
	}
	if len(filas) == 0 {
		return 0, nil
	}

	n, err := db.Table("turno_asignaciones").InsertOrIgnore(ctx, filas...)
	if err != nil {
		return 0, fmt.Errorf("copiar horario: %w", err)
	}

	return int(n), nil
}

func conjunto(ids []int64) map[int64]bool {
	m := make(map[int64]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}

	return m
}

func Store(r *web.Request) *web.Response {
	_, copiadas, fail := Copiar(r)
	if fail != nil {
		return fail
	}

	toast := "La semana ya tenía todo asignado"
	if copiadas > 0 {
		toast = fmt.Sprintf("Semana anterior copiada (%d asignaciones)", copiadas)
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
