// Package inventario mueve el stock de insumos de una sucursal y deja cada cambio en el kardex.
package inventario

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// Cambio es un movimiento por aplicar. En un ajuste, Cantidad es lo contado (el nuevo saldo);
// en los demás tipos es cuánto entra (positivo) o sale (negativo).
type Cambio struct {
	InsumoID int64
	Tipo     string
	Cantidad numeric.Decimal
	Motivo   *string
	PedidoID *int64
	// Para lo que entra: el lote que se crea.
	VenceEn *date.Date
	Codigo  *string
	Costo   *numeric.Decimal
	// Para lo que sale: de qué lote. Sin él, se gasta primero el que vence antes.
	LoteID *int64
}

// Mover aplica los cambios en orden. Debe correr dentro de una transacción: bloquea el stock de
// cada insumo para que dos ventas a la vez no pisen el saldo. El stock puede quedar negativo:
// una cuenta mal hecha en el almacén no debe frenar una venta.
func Mover(ctx context.Context, sucursalID int64, userID *int64, cambios []Cambio) ([]models.InventarioMovimiento, error) {
	hechos, err := Aplicar(ctx, sucursalID, userID, cambios)
	if err != nil {
		return nil, err
	}
	movimientos := make([]models.InventarioMovimiento, len(hechos))
	for i, h := range hechos {
		movimientos[i] = h.Movimiento
	}

	return movimientos, nil
}

// Consumo es lo que una salida sacó de un lote (el lote, como estaba antes de sacar).
type Consumo struct {
	Lote     models.InsumoLote
	Cantidad numeric.Decimal
}

// Hecho es un cambio ya aplicado: su movimiento en el kardex y, si sacó stock, de qué lotes salió.
type Hecho struct {
	Movimiento models.InventarioMovimiento
	Consumos   []Consumo
}

// Costo es lo que valía lo que salió: cada parte al costo de su lote y, si el lote no lo tiene o lo
// que salió no estaba en lotes (stock anterior a ellos), al costo de respaldo.
func (h Hecho) Costo(respaldo numeric.Decimal) numeric.Decimal {
	var total, enLotes numeric.Decimal
	for _, c := range h.Consumos {
		costo := respaldo
		if c.Lote.Costo != nil && c.Lote.Costo.Sign() > 0 {
			costo = *c.Lote.Costo
		}
		total = total.Add(c.Cantidad.Mul(costo))
		enLotes = enLotes.Add(c.Cantidad)
	}
	if resto := h.Movimiento.Cantidad.Neg().Sub(enLotes); resto.Sign() > 0 {
		total = total.Add(resto.Mul(respaldo))
	}

	return total
}

// Aplicar es Mover, pero devuelve además de qué lotes salió cada cambio: con eso se sabe a qué costo
// salió lo que se traslada o se gasta en una producción.
func Aplicar(ctx context.Context, sucursalID int64, userID *int64, cambios []Cambio) ([]Hecho, error) {
	hechos := make([]Hecho, 0, len(cambios))
	for _, c := range cambios {
		ahora := time.Now()
		_, err := db.Table("insumo_stocks").Upsert(ctx,
			[]db.Values{{"insumo_id": c.InsumoID, "sucursal_id": sucursalID, "cantidad": 0, "created_at": ahora, "updated_at": ahora}},
			[]string{"insumo_id", "sucursal_id"},
			[]string{"updated_at"},
		)
		if err != nil {
			return nil, err
		}

		stock, err := model.Query[models.InsumoStock]().
			WhereEq("insumo_id", c.InsumoID).WhereEq("sucursal_id", sucursalID).
			LockForUpdate().First(ctx)
		if err != nil {
			return nil, err
		}

		delta := c.Cantidad
		if c.Tipo == models.MovAjuste {
			delta = c.Cantidad.Sub(stock.Cantidad)
		}
		saldo := stock.Cantidad.Add(delta).Round(3)
		if err := model.Update(ctx, &stock, db.Values{"cantidad": saldo}); err != nil {
			return nil, err
		}

		loteID, consumos, err := moverLotes(ctx, sucursalID, c, delta)
		if err != nil {
			return nil, err
		}

		movimiento := models.InventarioMovimiento{
			SucursalID: sucursalID,
			InsumoID:   c.InsumoID,
			UserID:     userID,
			PedidoID:   c.PedidoID,
			LoteID:     loteID,
			Tipo:       c.Tipo,
			Cantidad:   delta.Round(3),
			Saldo:      saldo,
			Motivo:     c.Motivo,
		}
		if err := model.Create(ctx, &movimiento); err != nil {
			return nil, err
		}
		hechos = append(hechos, Hecho{Movimiento: movimiento, Consumos: consumos})
	}

	return hechos, nil
}

// DescontarVenta saca de la sucursal lo que llevan, según su receta, los platos enviados a cocina.
// Los productos sin receta (o con insumos ya borrados) no descuentan nada. Un combo descuenta
// además la receta de cada plato elegido, y una opción de modificador el insumo que gasta.
func DescontarVenta(ctx context.Context, pedido models.Pedido, items []models.PedidoItem, userID int64) error {
	porProducto := map[int64]int64{}
	porOpcion := map[int64]int64{}
	for _, item := range items {
		porProducto[item.ProductoID] += int64(item.Cantidad)
		for _, e := range item.Elecciones() {
			switch {
			case e.ProductoID != nil:
				porProducto[*e.ProductoID] += int64(item.Cantidad)
			case e.OpcionID != nil:
				porOpcion[*e.OpcionID] += int64(item.Cantidad)
			}
		}
	}
	if len(porProducto) == 0 {
		return nil
	}

	recetas, err := model.Query[models.Receta]().WhereIn("producto_id", slices.Collect(maps.Keys(porProducto))).Get(ctx)
	if err != nil {
		return err
	}
	gasto := map[int64]numeric.Decimal{}
	for _, r := range recetas {
		gasto[r.InsumoID] = gasto[r.InsumoID].Add(r.Cantidad.Mul(numeric.FromInt(porProducto[r.ProductoID])))
	}

	if len(porOpcion) > 0 {
		opciones, err := model.Query[models.ModificadorOpcion]().WhereIn("id", slices.Collect(maps.Keys(porOpcion))).
			WhereNotNull("insumo_id").WhereNotNull("cantidad").Get(ctx)
		if err != nil {
			return err
		}
		for _, o := range opciones {
			gasto[*o.InsumoID] = gasto[*o.InsumoID].Add(o.Cantidad.Mul(numeric.FromInt(porOpcion[o.ID])))
		}
	}
	if len(gasto) == 0 {
		return nil
	}
	orden := slices.Sorted(maps.Keys(gasto))

	motivo := fmt.Sprintf("Pedido #%d", pedido.ID)
	cambios := make([]Cambio, len(orden))
	for i, insumo := range orden {
		cambios[i] = Cambio{InsumoID: insumo, Tipo: models.MovVenta, Cantidad: gasto[insumo].Neg(), Motivo: &motivo, PedidoID: &pedido.ID}
	}
	_, err = Mover(ctx, pedido.SucursalID, &userID, cambios)

	return err
}

// moverLotes refleja el cambio en los lotes: lo que entra abre un lote (sin fecha si es un
// sobrante de ajuste) y lo que sale se descuenta del lote dado o, si no, del que vence antes.
// Si los lotes no alcanzan (stock anterior a los lotes, o en negativo) se descuenta lo que hay.
func moverLotes(ctx context.Context, sucursalID int64, c Cambio, delta numeric.Decimal) (*int64, []Consumo, error) {
	if delta.Sign() > 0 {
		lote := models.InsumoLote{
			InsumoID:        c.InsumoID,
			SucursalID:      sucursalID,
			Codigo:          c.Codigo,
			VenceEn:         c.VenceEn,
			CantidadInicial: delta.Round(3),
			Cantidad:        delta.Round(3),
			Costo:           c.Costo,
		}
		if err := model.Create(ctx, &lote); err != nil {
			return nil, nil, err
		}

		return &lote.ID, nil, nil
	}
	if delta.Sign() == 0 {
		return c.LoteID, nil, nil
	}

	consulta := model.Query[models.InsumoLote]().
		WhereEq("sucursal_id", sucursalID).
		WhereEq("insumo_id", c.InsumoID).
		WhereGt("cantidad", 0).
		OrderByRaw("vence_en is null, vence_en, id").
		LockForUpdate()
	if c.LoteID != nil {
		consulta = consulta.WhereEq("id", *c.LoteID)
	}
	lotes, err := consulta.Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	var consumos []Consumo
	falta := delta.Neg()
	for _, lote := range lotes {
		if falta.Sign() <= 0 {
			break
		}
		saca := falta
		if lote.Cantidad.Cmp(saca) < 0 {
			saca = lote.Cantidad
		}
		consumos = append(consumos, Consumo{Lote: lote, Cantidad: saca})
		if err := model.Update(ctx, &lote, db.Values{"cantidad": lote.Cantidad.Sub(saca).Round(3)}); err != nil {
			return nil, nil, err
		}
		falta = falta.Sub(saca)
	}

	return c.LoteID, consumos, nil
}

// Existencias bloquea el stock de esos insumos en la sucursal, en orden de insumo como las ventas, y
// dice cuánto hay de cada uno; un insumo sin stock registrado tiene cero.
func Existencias(ctx context.Context, sucursalID int64, insumoIDs []int64) (map[int64]numeric.Decimal, error) {
	ids := slices.Sorted(slices.Values(insumoIDs))
	hay := make(map[int64]numeric.Decimal, len(ids))
	if len(ids) == 0 {
		return hay, nil
	}
	stocks, err := model.Query[models.InsumoStock]().
		WhereEq("sucursal_id", sucursalID).WhereIn("insumo_id", slices.Compact(ids)).
		OrderBy("insumo_id").LockForUpdate().Get(ctx)
	for _, s := range stocks {
		hay[s.InsumoID] = s.Cantidad
	}

	return hay, err
}
