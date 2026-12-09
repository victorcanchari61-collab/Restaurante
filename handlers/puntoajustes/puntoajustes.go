// Package puntoajustes suma o quita puntos a un cliente a mano, con su motivo.
package puntoajustes

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/descuentos"
	"app/models"
	"app/reglas"
)

type AjusteForm struct {
	Puntos int    `json:"puntos"`
	Nota   string `json:"nota"`
}

func (f *AjusteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Puntos, reglas.Requerido, reglas.MinNumero(-1000000), reglas.MaxNumero(1000000)).
			Label("puntos").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.Requerido, reglas.MaxTexto(150)).Label("motivo"),
	)
}

// Ajustar lo comparten la web y la API.
func Ajustar(r *web.Request) (models.Cliente, *web.Response) {
	if err := auth.Authorize(r, models.Can("puntos.movimiento")); err != nil {
		return models.Cliente{}, web.Fail(err)
	}

	cliente, err := model.FromRoute[models.Cliente](r, "cliente")
	if err != nil {
		return cliente, web.Fail(err)
	}

	form, err := r.Validate[AjusteForm]()
	if err != nil {
		return cliente, web.Fail(err)
	}
	if form.Puntos == 0 {
		return cliente, web.Invalid("puntos", "Escribe cuántos puntos sumar (o restar, con -).")
	}

	var fail *web.Response
	userID := models.CurrentUser(r).ID
	nota := strings.TrimSpace(form.Nota)
	err = db.Transaction(r, func(ctx context.Context) error {
		cliente, err = model.Query[models.Cliente]().WhereEq("id", cliente.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if cliente.Puntos+form.Puntos < 0 {
			fail = web.Invalid("puntos", fmt.Sprintf("%s solo tiene %d puntos.", cliente.Nombre, cliente.Puntos))
			return nil
		}
		if err := descuentos.Mover(ctx, cliente, nil, &userID, models.PuntosAjuste, form.Puntos, &nota); err != nil {
			return err
		}
		cliente.Puntos += form.Puntos

		return nil
	})
	if err != nil {
		return cliente, web.Fail(err)
	}

	return cliente, fail
}

func Store(r *web.Request) *web.Response {
	cliente, fail := Ajustar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%s ahora tiene %d puntos", cliente.Nombre, cliente.Puntos))

	return web.Back()
}
