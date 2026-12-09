// Package tomacierres cierra una toma de inventario: deja el stock de cada insumo contado en lo
// que se contó, con un ajuste en el kardex.
//
// El ajuste se calcula contra el stock al cerrar, no contra la foto del inicio: si entre medio se
// vendió algo, el stock final igual queda en lo contado. Por eso conviene cerrar apenas se termina
// de contar. Las líneas sin contar no se ajustan (quedan "sin cambio").
package tomacierres

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/handlers/tomas"
	"app/inventario"
	"app/models"
)

// Cerrar lo comparten la web y la API.
func Cerrar(r *web.Request) (models.TomaInventario, *web.Response) {
	if err := auth.Authorize(r, models.Can("toma.cerrar")); err != nil {
		return models.TomaInventario{}, web.Fail(err)
	}

	toma, fail := tomas.DelUsuario(r)
	if fail != nil {
		return toma, fail
	}

	userID := models.CurrentUser(r).ID
	err := db.Transaction(r, func(ctx context.Context) (err error) {
		if toma, err = tomas.Bloqueada(ctx, toma.ID); err != nil {
			return err
		}
		switch {
		case toma.Estado != models.TomaEnCurso:
			fail = web.Invalid("toma", "Esta toma ya no está en curso.")
		case toma.Contadas == 0:
			fail = web.Invalid("toma", "Aún no se contó ningún insumo.")
		}
		if fail != nil {
			return nil
		}

		return ajustar(ctx, &toma, userID)
	})
	if err != nil {
		return toma, web.Fail(err)
	}
	if fail != nil {
		return toma, fail
	}

	toma, err = tomas.Detalle(r, toma.ID)
	if err != nil {
		return toma, web.Fail(err)
	}

	return toma, nil
}

// ajustar lleva cada insumo contado a lo contado y anota en cada línea el stock que había al cerrar
// y el ajuste aplicado. Bloquea los stocks en orden de insumo, como las ventas, para no cruzarse.
func ajustar(ctx context.Context, toma *models.TomaInventario, userID int64) error {
	lineas, err := model.Query[models.TomaLinea]().
		WhereEq("toma_inventario_id", toma.ID).OrderBy("insumo_id").Get(ctx)
	if err != nil {
		return err
	}
	cierre, err := stockAlCierre(ctx, toma.SucursalID, lineas)
	if err != nil {
		return err
	}

	motivo := fmt.Sprintf("Toma de inventario #%d", toma.ID)
	var cambios []inventario.Cambio
	for _, l := range lineas {
		if l.CantidadContada != nil && l.CantidadContada.Cmp(cierre[l.InsumoID]) != 0 {
			cambios = append(cambios, inventario.Cambio{
				InsumoID: l.InsumoID, Tipo: models.MovAjuste, Cantidad: *l.CantidadContada, Motivo: &motivo,
			})
		}
	}
	movimientos, err := inventario.Mover(ctx, toma.SucursalID, &userID, cambios)
	if err != nil {
		return err
	}
	movimientoDe := make(map[int64]int64, len(movimientos))
	for _, m := range movimientos {
		movimientoDe[m.InsumoID] = m.ID
	}

	for _, l := range lineas {
		valores := db.Values{"stock_cierre": cierre[l.InsumoID]}
		if l.CantidadContada != nil {
			valores["ajuste"] = l.CantidadContada.Sub(cierre[l.InsumoID]).Round(3)
		}
		if id, ok := movimientoDe[l.InsumoID]; ok {
			valores["inventario_movimiento_id"] = id
		}
		if err := model.Update(ctx, &l, valores); err != nil {
			return err
		}
	}

	if err := model.Update(ctx, toma, db.Values{"estado": models.TomaCerrada, "cerrada_en": time.Now()}); err != nil {
		return err
	}

	return tomas.Resumir(ctx, toma)
}

func stockAlCierre(ctx context.Context, sucursalID int64, lineas []models.TomaLinea) (map[int64]numeric.Decimal, error) {
	ids := make([]any, len(lineas))
	cierre := make(map[int64]numeric.Decimal, len(lineas))
	for i, l := range lineas {
		ids[i] = l.InsumoID
		cierre[l.InsumoID] = numeric.Decimal{}.Round(3)
	}
	stocks, err := model.Query[models.InsumoStock]().
		WhereEq("sucursal_id", sucursalID).WhereIn("insumo_id", ids).
		OrderBy("insumo_id").LockForUpdate().Get(ctx)
	for _, s := range stocks {
		cierre[s.InsumoID] = s.Cantidad
	}

	return cierre, err
}

func Store(r *web.Request) *web.Response {
	toma, fail := Cerrar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Toma #%d cerrada: stock ajustado", toma.ID))

	return web.Back()
}
