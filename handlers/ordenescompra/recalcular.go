package ordenescompra

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// Recalcular vuelve a sumar lo que llegó a cada sucursal según las recepciones cuya compra sigue
// registrada (anular la compra de una recepción la descuenta), lo anota en los requerimientos que la
// orden consolida y la deja enviada, parcial o recibida. Debe correr en una transacción.
func Recalcular(ctx context.Context, ordenID int64) error {
	orden, err := Bloqueada(ctx, ordenID)
	if err != nil {
		return err
	}

	type suma struct {
		OrdenCompraDestinoID int64
		Recibida             numeric.Decimal
	}
	sumas, err := db.Table("orden_compra_recepcion_items as ri").
		Join("orden_compra_recepciones as r", "r.id", "=", "ri.orden_compra_recepcion_id").
		Join("compras as c", "c.id", "=", "r.compra_id").
		WhereEq("r.orden_compra_id", ordenID).WhereEq("c.estado", models.CompraRegistrada).
		Select("ri.orden_compra_destino_id").SelectRaw("sum(ri.cantidad) as recibida").
		GroupBy("ri.orden_compra_destino_id").Get[suma](ctx)
	if err != nil {
		return err
	}
	llego := map[int64]numeric.Decimal{}
	for _, s := range sumas {
		llego[s.OrdenCompraDestinoID] = s.Recibida.Round(3)
	}

	items, err := model.Query[models.OrdenCompraItem]().WhereEq("orden_compra_id", ordenID).With("destinos").Get(ctx)
	if err != nil {
		return err
	}
	type clave struct{ insumo, sucursal int64 }
	porDestino := map[clave]numeric.Decimal{}
	completa, algo := true, false
	for _, item := range items {
		for _, d := range item.Destinos {
			recibida := llego[d.ID].Round(3)
			if recibida.Cmp(d.Recibida) != 0 {
				if err := model.Update(ctx, &d, db.Values{"recibida": recibida}); err != nil {
					return err
				}
			}
			porDestino[clave{item.InsumoID, d.SucursalID}] = recibida
			completa = completa && recibida.Cmp(d.Cantidad) >= 0
			algo = algo || recibida.Sign() > 0
		}
	}

	if err := anotarRequerimientos(ctx, ordenID, func(insumoID, sucursalID int64) numeric.Decimal {
		return porDestino[clave{insumoID, sucursalID}]
	}); err != nil {
		return err
	}

	if !orden.PorRecibir() && orden.Estado != models.OrdenRecibida {
		return nil
	}
	estado := models.OrdenEnviada
	switch {
	case completa:
		estado = models.OrdenRecibida
	case algo:
		estado = models.OrdenParcial
	}
	if estado == orden.Estado {
		return nil
	}

	return model.Update(ctx, &orden, db.Values{"estado": estado})
}

// anotarRequerimientos reparte lo que llegó de cada insumo a cada sucursal entre los ítems de sus
// requerimientos, en orden y hasta lo que pidió cada uno.
func anotarRequerimientos(ctx context.Context, ordenID int64, llego func(insumoID, sucursalID int64) numeric.Decimal) error {
	ligados := db.Table("orden_compra_requerimiento").Select("requerimiento_id").WhereEq("orden_compra_id", ordenID)
	requerimientos, err := model.Query[models.Requerimiento]().WhereIn("id", ligados).With("items").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	type clave struct{ insumo, sucursal int64 }
	repartido := map[clave]numeric.Decimal{}
	for _, req := range requerimientos {
		for _, item := range req.Items {
			if item.InsumoID == nil {
				continue
			}
			k := clave{*item.InsumoID, req.SucursalID}
			queda := llego(k.insumo, k.sucursal).Sub(repartido[k])
			toca := item.Pedida()
			if queda.Cmp(toca) < 0 {
				toca = queda
			}
			if toca.Sign() < 0 {
				toca = numeric.Decimal{}
			}
			toca = toca.Round(3)
			repartido[k] = repartido[k].Add(toca)
			if item.CantidadRecibida != nil && item.CantidadRecibida.Cmp(toca) == 0 {
				continue
			}
			if err := model.Update(ctx, &item, db.Values{"cantidad_recibida": toca}); err != nil {
				return err
			}
		}
	}

	return nil
}

// Cantidad escribe una cantidad sin ceros de más: 2.500 → 2.5.
func Cantidad(d numeric.Decimal) string {
	s := d.Round(3).String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}

	return s
}

// CompraAnulada recalcula la orden cuya recepción registró esa compra, si la hay: lo que llegó con
// ella ya no cuenta. Debe correr en la transacción que anula la compra, después de anularla.
func CompraAnulada(ctx context.Context, compraID int64) error {
	ordenes, err := db.Table("orden_compra_recepciones").WhereEq("compra_id", compraID).Pluck[int64](ctx, "orden_compra_id")
	if err != nil {
		return err
	}
	for _, id := range ordenes {
		if err := Recalcular(ctx, id); err != nil {
			return err
		}
	}

	return nil
}
