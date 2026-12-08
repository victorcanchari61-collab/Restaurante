// Package mesajuntas junta mesas para un grupo grande y las separa: las unidas
// siguen a la mesa principal, que es la que lleva el pedido.
package mesajuntas

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/mesas"
	"app/models"
	"app/reglas"
)

type JuntarForm struct {
	Mesas []int64 `json:"mesas"`
}

func (f *JuntarForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mesas, reglas.Requerido, rule.Max(11).Message("Puedes juntar hasta :max mesas a la vez."),
			rule.Each(rule.Distinct.Message("Elegiste la misma mesa dos veces.")),
		).Label("mesas"),
	)
}

// Grupo devuelve la mesa principal seguida de las unidas a ella.
func Grupo(ctx context.Context, principal models.Mesa) ([]models.Mesa, error) {
	unidas, err := model.Query[models.Mesa]().WhereEq("unida_a", principal.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return append([]models.Mesa{principal}, unidas...), nil
}

// Juntar une a la mesa de la ruta otras mesas libres de su misma área; toman su estado.
func Juntar(r *web.Request) (models.Mesa, *web.Response) {
	if err := auth.Authorize(r, models.Can("mesa.estado")); err != nil {
		return models.Mesa{}, web.Fail(err)
	}

	principal, fail := mesas.MesaDelUsuario(r)
	if fail != nil {
		return principal, fail
	}
	if fail := mesas.NoUnida(principal); fail != nil {
		return principal, fail
	}
	if principal.Estado == models.MesaPorCobrar {
		return principal, web.Invalid("mesa", "La cuenta de esta mesa ya fue pedida.")
	}

	form, err := r.Validate[JuntarForm]()
	if err != nil {
		return principal, web.Fail(err)
	}
	if slices.Contains(form.Mesas, principal.ID) {
		return principal, web.Invalid("mesas", "No puedes juntar una mesa consigo misma.")
	}

	ids := make([]any, len(form.Mesas))
	for i, id := range form.Mesas {
		ids[i] = id
	}

	var invalida *web.Response
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.Mesa]().WhereEq("id", principal.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}

		elegidas, err := model.Query[models.Mesa]().WhereIn("id", ids).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(elegidas) != len(ids) {
			invalida = web.Invalid("mesas", "Alguna de las mesas elegidas no existe.")
			return nil
		}
		for _, m := range elegidas {
			if m.AreaID != principal.AreaID {
				invalida = web.Invalid("mesas", "Solo puedes juntar mesas de la misma área.")
				return nil
			}
			if m.Estado != models.MesaLibre || m.UnidaA != nil {
				invalida = web.Invalid("mesas", "La mesa "+m.Numero+" no está libre.")
				return nil
			}
		}

		conGrupo, err := model.Query[models.Mesa]().WhereIn("unida_a", ids).Exists(ctx)
		if err != nil {
			return err
		}
		if conGrupo {
			invalida = web.Invalid("mesas", "Una de las mesas ya tiene otras unidas; sepáralas primero.")
			return nil
		}

		_, err = model.Query[models.Mesa]().WhereIn("id", ids).
			Update(ctx, db.Values{"unida_a": principal.ID, "estado": principal.Estado})

		return err
	})
	if err != nil {
		return principal, web.Fail(err)
	}

	return principal, invalida
}

// Separar deshace el grupo: desde la principal suelta todas; desde una unida, solo esa. Las sueltas quedan libres.
func Separar(r *web.Request) (models.Mesa, *web.Response) {
	if err := auth.Authorize(r, models.Can("mesa.estado")); err != nil {
		return models.Mesa{}, web.Fail(err)
	}

	mesa, fail := mesas.MesaDelUsuario(r)
	if fail != nil {
		return mesa, fail
	}

	sueltas := model.Query[models.Mesa]().WhereEq("unida_a", mesa.ID)
	if mesa.UnidaA != nil {
		sueltas = model.Query[models.Mesa]().WhereEq("id", mesa.ID)
	}

	n, err := sueltas.Update(r, db.Values{"unida_a": nil, "estado": models.MesaLibre})
	if err != nil {
		return mesa, web.Fail(err)
	}
	if n == 0 {
		return mesa, web.Invalid("mesa", "Esta mesa no está junta con otra.")
	}

	return mesa, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Juntar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Mesas juntas")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := Separar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Mesas separadas")

	return web.Back()
}
