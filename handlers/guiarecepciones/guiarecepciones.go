// Package guiarecepciones confirma, en la sucursal de destino, que llegó lo trasladado entre locales
// de la empresa. Si la guía mueve el stock, recién entonces sale del origen y entra al destino: hasta
// la recepción, lo que viaja sigue contado en el origen.
package guiarecepciones

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/guias"
	"app/inventario"
	"app/models"
)

var errYaRecibida = errors.New("guía ya recibida")

// Recibir lo comparten la web y la API.
func Recibir(r *web.Request) (models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.recibir")); err != nil {
		return models.Guia{}, web.Fail(err)
	}

	g, fail := guias.DelUsuario(r)
	if fail != nil {
		return g, fail
	}
	if !g.EntreLocales() {
		return g, web.Invalid("guia", "Solo se reciben los traslados entre sucursales de la empresa.")
	}
	user := models.CurrentUser(r)
	if !user.EnSucursal(*g.DestinoSucursalID) {
		return g, web.Invalid("guia", "La recepción la confirma la sucursal de destino.")
	}
	if !g.Valida() {
		return g, web.Invalid("guia", "SUNAT aún no acepta la guía: no se puede recibir.")
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		actual, err := model.Query[models.Guia]().WhereEq("id", g.ID).With("items").LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if actual.RecibidaEn != nil {
			return errYaRecibida
		}
		if actual.MoverStock {
			if err := trasladar(ctx, actual, user.ID); err != nil {
				return err
			}
		}
		g = actual

		return model.Update(ctx, &g, db.Values{"recibida_en": time.Now(), "recibida_por_id": user.ID})
	})
	if errors.Is(err, errYaRecibida) {
		return g, web.Invalid("guia", "La guía ya se recibió.")
	}
	if err != nil {
		return g, web.Fail(err)
	}

	return g, nil
}

// trasladar saca los insumos del origen y los ingresa al destino (como un lote nuevo, al costo del
// insumo), con la guía en el motivo del kardex. El destino queda con los insumos asignados: si
// recibe stock de ellos, los usa.
func trasladar(ctx context.Context, g models.Guia, userID int64) error {
	ids := make([]int64, 0, len(g.Items))
	for _, item := range g.Items {
		ids = append(ids, *item.InsumoID)
	}
	if err := catalogo.Insumos.Asignar(ctx, *g.DestinoSucursalID, ids...); err != nil {
		return err
	}
	insumos, err := model.Query[models.Insumo]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return err
	}
	costos := map[int64]models.Insumo{}
	for _, i := range insumos {
		costos[i.ID] = i
	}

	motivo := "Guía " + g.Documento()
	salidas := make([]inventario.Cambio, len(g.Items))
	entradas := make([]inventario.Cambio, len(g.Items))
	for i, item := range g.Items {
		salidas[i] = inventario.Cambio{InsumoID: *item.InsumoID, Tipo: models.MovSalida, Cantidad: item.Cantidad.Neg(), Motivo: &motivo}
		entradas[i] = inventario.Cambio{InsumoID: *item.InsumoID, Tipo: models.MovEntrada, Cantidad: item.Cantidad, Motivo: &motivo}
		if insumo, ok := costos[*item.InsumoID]; ok && insumo.Costo.Sign() > 0 {
			entradas[i].Costo = &insumo.Costo
		}
	}

	if _, err := inventario.Mover(ctx, g.SucursalID, &userID, salidas); err != nil {
		return err
	}
	_, err = inventario.Mover(ctx, *g.DestinoSucursalID, &userID, entradas)

	return err
}

func Store(r *web.Request) *web.Response {
	g, fail := Recibir(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Guía "+g.Documento()+" recibida")

	return web.Back()
}
