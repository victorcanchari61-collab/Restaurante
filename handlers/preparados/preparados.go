// Package preparados guarda la receta de los insumos que se producen (salsas, masas, porciones): qué
// ingredientes lleva una tanda y cuánto rinde. Es del catálogo de la empresa, como los insumos.
package preparados

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/models"
	"app/reglas"
)

type PreparadoForm struct {
	// Solo al crear: el insumo que se produce.
	InsumoID     int64             `json:"insumo_id"`
	Rendimiento  numeric.Decimal   `json:"rendimiento"`
	Nota         *string           `json:"nota"`
	Ingredientes []IngredienteForm `json:"ingredientes"`
}

func (f *PreparadoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InsumoID, model.Exists[models.Insumo]().Message("Ese insumo no existe.")).
			Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Rendimiento, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("rendimiento").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&f.Ingredientes,
			rule.Required.Message("Agrega al menos un ingrediente."),
			rule.Max(50).Message("Una receta lleva como máximo :max ingredientes."),
		).Label("ingredientes"),
	)
}

type IngredienteForm struct {
	InsumoID int64           `json:"insumo_id"`
	Cantidad numeric.Decimal `json:"cantidad"`
}

func (i *IngredienteForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.InsumoID, reglas.Requerido, model.Exists[models.Insumo]().Message("Este insumo no existe.")).
			Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

// Todos trae los preparados con su insumo e ingredientes, por nombre.
func Todos(ctx context.Context) ([]models.Preparado, error) {
	preparados, err := model.Query[models.Preparado]().With("insumo", "ingredientes.insumo").Get(ctx)
	slices.SortFunc(preparados, func(a, b models.Preparado) int {
		return cmp.Or(strings.Compare(strings.ToLower(nombre(a)), strings.ToLower(nombre(b))), cmp.Compare(a.ID, b.ID))
	})

	return preparados, err
}

// Detalle trae el preparado con su insumo e ingredientes.
func Detalle(ctx context.Context, id int64) (models.Preparado, error) {
	return model.Query[models.Preparado]().WhereEq("id", id).With("insumo", "ingredientes.insumo").First(ctx)
}

// Crear lo comparten la web y la API.
func Crear(r *web.Request) (models.Preparado, *web.Response) {
	if err := auth.Authorize(r, models.Can("produccion.edit")); err != nil {
		return models.Preparado{}, web.Fail(err)
	}

	form, err := r.Validate[PreparadoForm]()
	if err != nil {
		return models.Preparado{}, web.Fail(err)
	}
	if form.InsumoID == 0 {
		return models.Preparado{}, web.Invalid("insumo_id", "Elige el insumo que se produce.")
	}
	ya, err := model.Query[models.Preparado]().WhereEq("insumo_id", form.InsumoID).Exists(r)
	if err != nil {
		return models.Preparado{}, web.Fail(err)
	}
	if ya {
		return models.Preparado{}, web.Invalid("insumo_id", "Ese insumo ya tiene su receta de preparado.")
	}

	preparado := models.Preparado{InsumoID: form.InsumoID}
	if fail := guardar(r, &preparado, form, true); fail != nil {
		return preparado, fail
	}

	return preparado, nil
}

// Actualizar cambia el rendimiento y la receta; el insumo que se produce no cambia.
func Actualizar(r *web.Request) (models.Preparado, *web.Response) {
	if err := auth.Authorize(r, models.Can("produccion.edit")); err != nil {
		return models.Preparado{}, web.Fail(err)
	}

	preparado, err := model.FromRoute[models.Preparado](r, "preparado")
	if err != nil {
		return preparado, web.Fail(err)
	}
	form, err := r.Validate[PreparadoForm]()
	if err != nil {
		return preparado, web.Fail(err)
	}
	if fail := guardar(r, &preparado, form, false); fail != nil {
		return preparado, fail
	}

	return preparado, nil
}

// guardar revisa la receta y la deja como la enviada. Si el insumo aún no tiene costo, toma el que da
// la receta, para que el costo de los platos que lo usan no salga en cero antes de la primera producción.
func guardar(r *web.Request, preparado *models.Preparado, form PreparadoForm, nuevo bool) *web.Response {
	if form.Rendimiento.Sign() <= 0 {
		return web.Invalid("rendimiento", "El rendimiento debe ser mayor que 0.")
	}
	var invalidos validation.Errors
	vistos := map[int64]bool{}
	for n, i := range form.Ingredientes {
		campo := fmt.Sprintf("ingredientes.%d.", n)
		switch {
		case i.InsumoID == preparado.InsumoID:
			invalidos.Add(campo+"insumo_id", "Un preparado no se lleva a sí mismo.")
		case vistos[i.InsumoID]:
			invalidos.Add(campo+"insumo_id", "Este insumo ya está en la receta.")
		}
		vistos[i.InsumoID] = true
		if i.Cantidad.Sign() <= 0 {
			invalidos.Add(campo+"cantidad", "La cantidad debe ser mayor que 0.")
		}
	}
	if len(invalidos) > 0 {
		return web.InvalidErrors(invalidos)
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		valores := db.Values{"rendimiento": form.Rendimiento.Round(3), "nota": activos.Limpio(form.Nota)}
		if nuevo {
			preparado.Rendimiento, preparado.Nota = form.Rendimiento.Round(3), activos.Limpio(form.Nota)
			if err := model.Create(ctx, preparado); err != nil {
				return err
			}
		} else if err := model.Update(ctx, preparado, valores); err != nil {
			return err
		}

		if _, err := db.Table("preparado_ingredientes").WhereEq("preparado_id", preparado.ID).Delete(ctx); err != nil {
			return err
		}
		ingredientes := make([]models.PreparadoIngrediente, len(form.Ingredientes))
		for n, i := range form.Ingredientes {
			ingredientes[n] = models.PreparadoIngrediente{PreparadoID: preparado.ID, InsumoID: i.InsumoID, Cantidad: i.Cantidad.Round(3)}
		}
		if err := model.CreateMany(ctx, ingredientes); err != nil {
			return err
		}

		return costoInicial(ctx, *preparado, ingredientes)
	})
	if err != nil {
		return web.Fail(err)
	}

	detalle, err := Detalle(r, preparado.ID)
	if err != nil {
		return web.Fail(err)
	}
	*preparado = detalle

	return nil
}

// costoInicial le pone al insumo del preparado, si aún no tiene costo, lo que cuesta una unidad según
// la receta y el costo de sus ingredientes.
func costoInicial(ctx context.Context, preparado models.Preparado, ingredientes []models.PreparadoIngrediente) error {
	insumo, err := model.Query[models.Insumo]().WhereEq("id", preparado.InsumoID).First(ctx)
	if err != nil || insumo.Costo.Sign() > 0 {
		return err
	}
	ids := make([]int64, len(ingredientes))
	for n, i := range ingredientes {
		ids[n] = i.InsumoID
	}
	insumos, err := model.Query[models.Insumo]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return err
	}
	costos := make(map[int64]numeric.Decimal, len(insumos))
	for _, i := range insumos {
		costos[i.ID] = i.Costo
	}

	var tanda numeric.Decimal
	for _, i := range ingredientes {
		tanda = tanda.Add(i.Cantidad.Mul(costos[i.InsumoID]))
	}
	if tanda.Sign() <= 0 {
		return nil
	}

	return model.Update(ctx, &insumo, db.Values{"costo": tanda.Div(preparado.Rendimiento, 4)})
}

// Eliminar quita la receta; el insumo y lo ya producido quedan.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("produccion.edit")); err != nil {
		return web.Fail(err)
	}

	preparado, err := model.FromRoute[models.Preparado](r, "preparado")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &preparado); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	preparado, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Receta de "+nombre(preparado)+" guardada")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	preparado, fail := Actualizar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Receta de "+nombre(preparado)+" guardada")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Receta de preparado eliminada")

	return web.Back()
}

func nombre(p models.Preparado) string {
	if p.Insumo == nil {
		return "preparado"
	}

	return p.Insumo.Nombre
}
