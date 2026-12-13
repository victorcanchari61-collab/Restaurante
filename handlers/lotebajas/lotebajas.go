// Package lotebajas saca del stock lo que queda de un lote: vencido, malogrado o perdido.
package lotebajas

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/mermas"
	"app/models"
	"app/reglas"
)

type BajaForm struct {
	Motivo string `json:"motivo"`
}

func (f *BajaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, reglas.Requerido, reglas.MaxTexto(150)).Label("motivo"),
	)
}

// DarDeBaja deja el lote en cero como una merma (vencida si el lote ya venció; si no, "otro" con el
// motivo escrito como nota); lo comparten la web y la API.
func DarDeBaja(r *web.Request) (models.InventarioMovimiento, *web.Response) {
	var movimiento models.InventarioMovimiento
	if err := auth.Authorize(r, models.Can("stock.movimiento")); err != nil {
		return movimiento, web.Fail(err)
	}

	lote, err := model.FromRoute[models.InsumoLote](r, "lote")
	if err != nil {
		return movimiento, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(lote.SucursalID) {
		return movimiento, web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[BajaForm]()
	if err != nil {
		return movimiento, web.Fail(err)
	}
	if lote.Cantidad.Sign() <= 0 {
		return movimiento, web.Invalid("motivo", "Este lote ya no tiene nada.")
	}

	insumo, err := model.Query[models.Insumo]().WhereEq("id", lote.InsumoID).First(r)
	if err != nil {
		return movimiento, web.Fail(err)
	}
	nota := strings.TrimSpace(form.Motivo)
	userID := models.CurrentUser(r).ID
	merma := models.Merma{
		SucursalID:  lote.SucursalID,
		UserID:      &userID,
		InsumoID:    &insumo.ID,
		LoteID:      &lote.ID,
		Descripcion: insumo.Nombre,
		Unidad:      insumo.Unidad,
		Cantidad:    lote.Cantidad,
		Motivo:      models.MermaOtro,
		Nota:        &nota,
	}
	if lote.VenceEn != nil && lote.VenceEn.Before(date.Of(models.Ahora())) {
		merma.Motivo = models.MermaVencido
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		hechos, err := mermas.Sacar(ctx, &merma, map[int64]numeric.Decimal{insumo.ID: lote.Cantidad})
		if err != nil {
			return err
		}
		movimiento = hechos[0]

		return nil
	})
	if err != nil {
		return movimiento, web.Fail(err)
	}

	return movimiento, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := DarDeBaja(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Lote dado de baja como merma")

	return web.Back()
}
