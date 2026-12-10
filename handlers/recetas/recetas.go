// Package recetas guarda qué insumos, y cuánto de cada uno, lleva una porción de un producto.
package recetas

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/productos"
	"app/models"
	"app/reglas"
)

type RecetaForm struct {
	Insumos []RecetaInsumo `json:"insumos"`
}

func (f *RecetaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Insumos, rule.Max(50).Message("Una receta lleva como máximo :max insumos.")).Label("insumos"),
	)
}

type RecetaInsumo struct {
	InsumoID int64           `json:"insumo_id"`
	Cantidad numeric.Decimal `json:"cantidad"`
}

func (i *RecetaInsumo) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.InsumoID, reglas.Requerido,
			model.Exists[models.Insumo]().Message("Este insumo no existe."),
		).Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

// Guardar reemplaza la receta del producto por la enviada; una lista vacía la borra.
func Guardar(r *web.Request) (models.Producto, *web.Response) {
	if err := auth.Authorize(r, models.Can("producto.edit")); err != nil {
		return models.Producto{}, web.Fail(err)
	}

	producto, fail := productos.DelUsuario(r)
	if fail != nil {
		return producto, fail
	}

	form, err := r.Validate[RecetaForm]()
	if err != nil {
		return producto, web.Fail(err)
	}

	ids := make([]int64, len(form.Insumos))
	for i, item := range form.Insumos {
		ids[i] = item.InsumoID
	}
	asignados, err := catalogo.Insumos.Asignados(r, producto.SucursalID, ids)
	if err != nil {
		return producto, web.Fail(err)
	}

	var invalidos validation.Errors
	vistos := map[int64]bool{}
	for i, item := range form.Insumos {
		if !asignados[item.InsumoID] {
			invalidos.Add(fmt.Sprintf("insumos.%d.insumo_id", i), catalogo.Insumos.NoAsignado())
		}
		if item.Cantidad.Sign() <= 0 {
			invalidos.Add(fmt.Sprintf("insumos.%d.cantidad", i), "La cantidad debe ser mayor que 0.")
		}
		if vistos[item.InsumoID] {
			invalidos.Add(fmt.Sprintf("insumos.%d.insumo_id", i), "Este insumo ya está en la receta.")
		}
		vistos[item.InsumoID] = true
	}
	if len(invalidos) > 0 {
		return producto, web.InvalidErrors(invalidos)
	}

	recetas := make([]models.Receta, len(form.Insumos))
	for i, item := range form.Insumos {
		recetas[i] = models.Receta{ProductoID: producto.ID, InsumoID: item.InsumoID, Cantidad: item.Cantidad.Round(3)}
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("recetas").WhereEq("producto_id", producto.ID).Delete(ctx); err != nil {
			return err
		}
		if len(recetas) == 0 {
			return nil
		}

		return model.CreateMany(ctx, recetas)
	})
	if err != nil {
		return producto, web.Fail(err)
	}
	producto.Recetas = recetas

	return producto, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Receta guardada")

	return web.Back()
}
