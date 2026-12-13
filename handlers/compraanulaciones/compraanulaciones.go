// Package compraanulaciones anula una compra registrada por error: los insumos salen del lote que
// abrieron, los bienes se dan de baja y el efectivo que salió de una caja aún abierta vuelve a ella.
package compraanulaciones

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/compras"
	"app/handlers/ordenescompra"
	"app/inventario"
	"app/models"
	"app/reglas"
)

type AnulacionForm struct {
	Motivo string `json:"motivo"`
}

func (f *AnulacionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, reglas.Requerido, reglas.MaxTexto(255)).Label("motivo"),
	)
}

// Anular lo comparten la web y la API.
func Anular(r *web.Request) (models.Compra, *web.Response) {
	if err := auth.Authorize(r, models.Can("compra.anular")); err != nil {
		return models.Compra{}, web.Fail(err)
	}

	compra, fail := compras.DelUsuario(r)
	if fail != nil {
		return compra, fail
	}
	if compra.Estado == models.CompraAnulada {
		return compra, web.Invalid("motivo", "Esta compra ya está anulada.")
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return compra, web.Fail(err)
	}

	motivo := strings.TrimSpace(form.Motivo)
	detalle := fmt.Sprintf("Compra #%d anulada", compra.ID)
	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		items, err := model.Query[models.CompraItem]().WhereEq("compra_id", compra.ID).Get(ctx)
		if err != nil {
			return err
		}
		var cambios []inventario.Cambio
		for _, item := range items {
			if item.InsumoID != nil {
				cambios = append(cambios, inventario.Cambio{
					InsumoID: *item.InsumoID, Tipo: models.MovSalida, Cantidad: item.Cantidad.Neg(),
					Motivo: &detalle, LoteID: item.LoteID,
				})
				continue
			}
			if item.ActivoID != nil {
				if err := darDeBaja(ctx, *item.ActivoID, userID, detalle); err != nil {
					return err
				}
			}
		}
		if _, err := inventario.Mover(ctx, compra.SucursalID, &userID, cambios); err != nil {
			return err
		}
		if err := devolverEfectivo(ctx, compra.ID, userID, detalle); err != nil {
			return err
		}
		if compra.DetraccionMovimientoID != nil {
			if err := bancos.Anular(ctx, *compra.DetraccionMovimientoID, userID); err != nil {
				return err
			}
		}

		if err := model.Update(ctx, &compra, db.Values{
			"estado":           models.CompraAnulada,
			"anulada_en":       time.Now(),
			"motivo_anulacion": motivo,
		}); err != nil {
			return err
		}

		return ordenescompra.CompraAnulada(ctx, compra.ID)
	})
	if err != nil {
		return compra, web.Fail(err)
	}

	return compra, nil
}

func darDeBaja(ctx context.Context, activoID, userID int64, detalle string) error {
	activo, err := model.Query[models.Activo]().WhereEq("id", activoID).First(ctx)
	if err != nil || activo.Estado == models.ActivoBaja {
		return err
	}
	err = model.Update(ctx, &activo, db.Values{"estado": models.ActivoBaja, "baja_en": time.Now(), "motivo_baja": detalle})
	if err != nil {
		return err
	}

	return activos.Registrar(ctx, activo.ID, &userID, models.ActivoMovBaja, detalle)
}

func devolverEfectivo(ctx context.Context, compraID, userID int64, detalle string) error {
	pagos, err := model.Query[models.CompraPago]().WhereEq("compra_id", compraID).WhereNotNull("caja_movimiento_id").Get(ctx)
	if err != nil {
		return err
	}
	for _, pago := range pagos {
		if err := cajas.Devolver(ctx, *pago.CajaMovimientoID, userID, detalle); err != nil {
			return err
		}
	}

	desdeCuenta, err := model.Query[models.CompraPago]().WhereEq("compra_id", compraID).WhereNotNull("cuenta_movimiento_id").Get(ctx)
	if err != nil {
		return err
	}
	for _, pago := range desdeCuenta {
		if err := bancos.Anular(ctx, *pago.CuentaMovimientoID, userID); err != nil {
			return err
		}
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	compra, fail := Anular(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Compra #%d anulada", compra.ID))

	return web.Back()
}
