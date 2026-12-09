// Package inventario mueve el stock de insumos de una sucursal y deja cada cambio en el kardex.
package inventario

import (
	"context"
	"fmt"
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
	movimientos := make([]models.InventarioMovimiento, 0, len(cambios))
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

		loteID, err := moverLotes(ctx, sucursalID, c, delta)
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
		movimientos = append(movimientos, movimiento)
	}

	return movimientos, nil
}

// DescontarVenta saca de la sucursal lo que llevan, según su receta, los platos enviados a cocina.
// Los productos sin receta (o con insumos ya borrados) no descuentan nada.
func DescontarVenta(ctx context.Context, pedido models.Pedido, items []models.PedidoItem, userID int64) error {
	porProducto := map[int64]int64{}
	productos := make([]any, 0, len(items))
	for _, item := range items {
		if _, ok := porProducto[item.ProductoID]; !ok {
			productos = append(productos, item.ProductoID)
		}
		porProducto[item.ProductoID] += int64(item.Cantidad)
	}
	if len(productos) == 0 {
		return nil
	}

	recetas, err := model.Query[models.Receta]().WhereIn("producto_id", productos).OrderBy("insumo_id").Get(ctx)
	if err != nil || len(recetas) == 0 {
		return err
	}

	gasto := map[int64]numeric.Decimal{}
	orden := []int64{}
	for _, r := range recetas {
		if _, ok := gasto[r.InsumoID]; !ok {
			orden = append(orden, r.InsumoID)
		}
		gasto[r.InsumoID] = gasto[r.InsumoID].Add(r.Cantidad.Mul(numeric.FromInt(porProducto[r.ProductoID])))
	}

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
func moverLotes(ctx context.Context, sucursalID int64, c Cambio, delta numeric.Decimal) (*int64, error) {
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
			return nil, err
		}

		return &lote.ID, nil
	}
	if delta.Sign() == 0 {
		return c.LoteID, nil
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
		return nil, err
	}

	falta := delta.Neg()
	for _, lote := range lotes {
		if falta.Sign() <= 0 {
			break
		}
		saca := falta
		if lote.Cantidad.Cmp(saca) < 0 {
			saca = lote.Cantidad
		}
		if err := model.Update(ctx, &lote, db.Values{"cantidad": lote.Cantidad.Sub(saca).Round(3)}); err != nil {
			return nil, err
		}
		falta = falta.Sub(saca)
	}

	return c.LoteID, nil
}
