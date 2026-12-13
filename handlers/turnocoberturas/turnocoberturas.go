// Package turnocoberturas fija cuánta gente de cada cargo necesita un turno (2 mozos, 1 cajero), todos
// los días o un día de la semana en particular. El horario avisa cuando no se llega.
package turnocoberturas

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/turnos"
	"app/models"
	"app/reglas"
)

type Cobertura struct {
	Cargo  string `json:"cargo"`
	Dia    int    `json:"dia"`
	Minimo int    `json:"minimo"`
}

func (c *Cobertura) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Cargo, reglas.Requerido, reglas.Opcion(models.CargosEmpleado...)).Label("cargo"),
		rule.Field(&c.Dia, reglas.MinNumero(0), reglas.MaxNumero(7)).Label("día").Invalid(reglas.NoEsNumero),
		rule.Field(&c.Minimo, reglas.MinNumero(0), reglas.MaxNumero(99)).Label("mínimo").Invalid(reglas.NoEsNumero),
	)
}

type CoberturaForm struct {
	Coberturas []Cobertura `json:"coberturas"`
}

func (f *CoberturaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Coberturas, rule.Max(80).Message("Pon como máximo :max reglas de cobertura.")).Label("coberturas"),
	)
}

// Guardar reemplaza la cobertura del turno; la comparten la web y la API.
func Guardar(r *web.Request) (models.Turno, *web.Response) {
	if err := auth.Authorize(r, models.Can("turno.edit")); err != nil {
		return models.Turno{}, web.Fail(err)
	}

	turno, fail := turnos.DelUsuario(r)
	if fail != nil {
		return turno, fail
	}

	form, err := r.Validate[CoberturaForm]()
	if err != nil {
		return turno, web.Fail(err)
	}
	vistas := map[Cobertura]bool{}
	for i, c := range form.Coberturas {
		clave := Cobertura{Cargo: c.Cargo, Dia: c.Dia}
		if vistas[clave] {
			return turno, web.Invalid(fmt.Sprintf("coberturas.%d.cargo", i), "Ese cargo ya está en la cobertura de ese día.")
		}
		vistas[clave] = true
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("turno_coberturas").WhereEq("turno_id", turno.ID).Delete(ctx); err != nil {
			return err
		}
		for _, c := range form.Coberturas {
			cobertura := models.TurnoCobertura{TurnoID: turno.ID, Cargo: c.Cargo, Dia: c.Dia, Minimo: c.Minimo}
			if err := model.Create(ctx, &cobertura); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		err = model.Load(r, &turno, "coberturas")
	}
	if err != nil {
		return turno, web.Fail(err)
	}

	return turno, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cobertura guardada")

	return web.Back()
}
