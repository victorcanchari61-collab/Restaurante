// Package requerimientoatenciones registra la compra de un requerimiento aprobado: los insumos
// entran al stock de la sucursal como lotes y el requerimiento queda atendido.
package requerimientoatenciones

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/requerimientos"
	"app/inventario"
	"app/models"
	"app/reglas"
)

type AtencionForm struct {
	Items []RecibidoForm `json:"items"`
}

func (f *AtencionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Required.Message("Indica qué llegó.")).Label("items"),
	)
}

// RecibidoForm es lo que llegó de un ítem, con su lote si es un insumo.
type RecibidoForm struct {
	ID       int64            `json:"id"`
	Cantidad numeric.Decimal  `json:"cantidad"`
	VenceEn  *date.Date       `json:"vence_en"`
	Codigo   *string          `json:"codigo"`
	Costo    *numeric.Decimal `json:"costo"`
}

func (i *RecibidoForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ID, reglas.Requerido).Label("ítem").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&i.Codigo, reglas.MaxTexto(40)).Label("lote"),
		rule.Field(&i.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
	)
}

// Atender registra lo recibido; lo comparten la web y la API.
func Atender(r *web.Request) (models.Requerimiento, *web.Response) {
	if err := auth.Authorize(r, models.Can("requerimiento.atender")); err != nil {
		return models.Requerimiento{}, web.Fail(err)
	}

	requerimiento, fail := requerimientos.DelUsuario(r)
	if fail != nil {
		return requerimiento, fail
	}
	if requerimiento.Estado != models.RequerimientoAprobado {
		return requerimiento, web.Invalid("requerimiento", "Solo se atiende un requerimiento aprobado.")
	}

	form, err := r.Validate[AtencionForm]()
	if err != nil {
		return requerimiento, web.Fail(err)
	}

	items := map[int64]models.RequerimientoItem{}
	for _, i := range requerimiento.Items {
		items[i.ID] = i
	}
	hoy := date.Of(models.Ahora())
	var invalidos validation.Errors
	for n, f := range form.Items {
		item, ok := items[f.ID]
		if !ok {
			invalidos.Add(fmt.Sprintf("items.%d.id", n), "Este ítem no es de este requerimiento.")
			continue
		}
		if f.Cantidad.Sign() <= 0 || item.Insumo == nil {
			continue
		}
		if item.Insumo.Perecible && f.VenceEn == nil {
			invalidos.Add(fmt.Sprintf("items.%d.vence_en", n), "Es perecible: indica su vencimiento.")
		}
		if f.VenceEn != nil && f.VenceEn.Before(hoy) {
			invalidos.Add(fmt.Sprintf("items.%d.vence_en", n), "Esa fecha ya pasó.")
		}
	}
	if len(invalidos) > 0 {
		return requerimiento, web.InvalidErrors(invalidos)
	}

	user := models.CurrentUser(r)
	motivo := fmt.Sprintf("Requerimiento #%d", requerimiento.ID)
	ahora := time.Now()
	err = db.Transaction(r, func(ctx context.Context) error {
		var cambios []inventario.Cambio
		for _, f := range form.Items {
			item := items[f.ID]
			recibido := f.Cantidad.Round(3)
			_, err := db.Table("requerimiento_items").WhereEq("id", item.ID).
				Update(ctx, db.Values{"cantidad_recibida": recibido, "updated_at": ahora})
			if err != nil {
				return err
			}
			if recibido.Sign() <= 0 {
				continue
			}
			if item.InsumoID == nil {
				if err := altaDeBien(ctx, requerimiento, item, f, recibido, user.ID); err != nil {
					return err
				}
				continue
			}
			cambios = append(cambios, inventario.Cambio{
				InsumoID: *item.InsumoID,
				Tipo:     models.MovEntrada,
				Cantidad: recibido,
				Motivo:   &motivo,
				VenceEn:  f.VenceEn,
				Codigo:   f.Codigo,
				Costo:    f.Costo,
			})
			if f.Costo != nil && f.Costo.Sign() > 0 {
				_, err := db.Table("insumos").WhereEq("id", *item.InsumoID).
					Update(ctx, db.Values{"costo": f.Costo.Round(4), "updated_at": ahora})
				if err != nil {
					return err
				}
			}
		}
		if _, err := inventario.Mover(ctx, requerimiento.SucursalID, &user.ID, cambios); err != nil {
			return err
		}

		return model.Update(ctx, &requerimiento, db.Values{
			"estado":       models.RequerimientoAtendido,
			"atendido_por": user.ID,
			"atendido_en":  ahora,
		})
	})
	if err != nil {
		return requerimiento, web.Fail(err)
	}

	return requerimiento, nil
}

// altaDeBien registra en Activos fijos el bien comprado, en la sucursal que lo pidió. Lo que se
// recibió se redondea a unidades enteras; la categoría queda en "otro" hasta que alguien la ajuste.
func altaDeBien(ctx context.Context, requerimiento models.Requerimiento, item models.RequerimientoItem,
	f RecibidoForm, recibido numeric.Decimal, userID int64) error {
	cantidad := int(recibido.Round(0).Float64())
	if cantidad < 1 {
		cantidad = 1
	}
	costo := item.Costo
	if f.Costo != nil && f.Costo.Sign() > 0 {
		costo = *f.Costo
	}
	hoy := date.Of(models.Ahora())
	activo := models.Activo{
		SucursalID:          requerimiento.SucursalID,
		Nombre:              item.Descripcion,
		Categoria:           "otro",
		Cantidad:            cantidad,
		Estado:              models.ActivoBueno,
		CompradoEn:          &hoy,
		RequerimientoItemID: &item.ID,
	}
	if costo.Sign() > 0 {
		c := costo.Round(2)
		activo.Costo = &c
	}

	return activos.Alta(ctx, &activo, &userID, fmt.Sprintf("Comprado por el requerimiento #%d", requerimiento.ID))
}

func Store(r *web.Request) *web.Response {
	if _, fail := Atender(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Compra registrada: los insumos entraron al stock")

	return web.Back()
}
