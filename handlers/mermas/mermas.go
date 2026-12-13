// Package mermas registra lo que una sucursal pierde, con su motivo: un insumo (de un lote, si se
// elige) o un plato de la carta, que pierde lo que lleva su receta. Lo perdido sale del stock como
// movimiento `merma` al costo de los lotes de donde salió; si no hay stock, no se registra.
package mermas

import (
	"context"
	"fmt"
	"maps"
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
	"app/handlers/areas"
	"app/handlers/ordenescompra"
	"app/inventario"
	"app/models"
	"app/reglas"
)

// Motivos es cómo se lee cada motivo.
var Motivos = map[string]string{
	models.MermaVencido:     "Vencido",
	models.MermaMalEstado:   "Mal estado",
	models.MermaPreparacion: "Preparación incorrecta",
	models.MermaDevolucion:  "Devolución del cliente",
	models.MermaAccidente:   "Accidente",
	models.MermaOtro:        "Otro",
}

type MermaForm struct {
	InsumoID   *int64          `json:"insumo_id"`
	ProductoID *int64          `json:"producto_id"`
	LoteID     *int64          `json:"lote_id"`
	Cantidad   numeric.Decimal `json:"cantidad"`
	Motivo     string          `json:"motivo"`
	Nota       *string         `json:"nota"`
}

func (f *MermaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InsumoID,
			rule.When(f.ProductoID == nil, reglas.Requerido),
			model.Exists[models.Insumo]().Message("Ese insumo no existe."),
		).Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ProductoID, model.Exists[models.Producto]().Message("Ese plato no existe.")).
			Label("plato").Invalid(reglas.NoEsNumero),
		rule.Field(&f.LoteID).Label("lote").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Motivo, reglas.Requerido, reglas.Opcion(models.MotivosMerma...)).Label("motivo"),
		rule.Field(&f.Nota, rule.When(f.Motivo == models.MermaOtro, reglas.Requerido), reglas.MaxTexto(255)).Label("nota"),
	)
}

// Registrar lo comparten la web y la API.
func Registrar(r *web.Request) (models.Merma, *web.Response) {
	var merma models.Merma
	if err := auth.Authorize(r, models.Can("merma.create")); err != nil {
		return merma, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return merma, fail
	}

	form, err := r.Validate[MermaForm]()
	if err != nil {
		return merma, web.Fail(err)
	}
	switch {
	case form.InsumoID != nil && form.ProductoID != nil:
		return merma, web.Invalid("producto_id", "Elige un insumo o un plato, no los dos.")
	case form.LoteID != nil && form.InsumoID == nil:
		return merma, web.Invalid("lote_id", "El lote solo se elige para un insumo.")
	case form.Cantidad.Sign() <= 0:
		return merma, web.Invalid("cantidad", "La cantidad debe ser mayor que 0.")
	}

	merma = models.Merma{
		SucursalID: sucursal.ID,
		LoteID:     form.LoteID,
		Cantidad:   form.Cantidad.Round(3),
		Motivo:     form.Motivo,
		Nota:       activos.Limpio(form.Nota),
	}
	var gasto map[int64]numeric.Decimal
	if form.ProductoID != nil {
		gasto, fail = deReceta(r, &merma, *form.ProductoID)
	} else {
		gasto, fail = deInsumo(r, &merma, *form.InsumoID)
	}
	if fail != nil {
		return merma, fail
	}

	userID := models.CurrentUser(r).ID
	merma.UserID = &userID
	err = db.Transaction(r, func(ctx context.Context) error {
		if fail, err = alcanza(ctx, merma, gasto); fail != nil || err != nil {
			return err
		}
		_, err := Sacar(ctx, &merma, gasto)

		return err
	})
	if err != nil {
		return merma, web.Fail(err)
	}
	if fail != nil {
		return merma, fail
	}

	merma, err = Detalle(r, merma.ID)
	if err != nil {
		return merma, web.Fail(err)
	}

	return merma, nil
}

func deInsumo(ctx context.Context, merma *models.Merma, insumoID int64) (map[int64]numeric.Decimal, *web.Response) {
	insumo, err := model.Query[models.Insumo]().WhereEq("id", insumoID).First(ctx)
	if err != nil {
		return nil, web.Fail(err)
	}
	if merma.LoteID != nil {
		ok, err := model.Query[models.InsumoLote]().
			WhereEq("id", *merma.LoteID).WhereEq("sucursal_id", merma.SucursalID).WhereEq("insumo_id", insumoID).Exists(ctx)
		if err != nil {
			return nil, web.Fail(err)
		}
		if !ok {
			return nil, web.Invalid("lote_id", "Ese lote no es de este insumo en la sucursal.")
		}
	}
	merma.InsumoID, merma.Descripcion, merma.Unidad = &insumo.ID, insumo.Nombre, insumo.Unidad

	return map[int64]numeric.Decimal{insumo.ID: merma.Cantidad}, nil
}

// deReceta es lo que pierde un plato de la sucursal: lo que lleva su receta por cada porción.
func deReceta(ctx context.Context, merma *models.Merma, productoID int64) (map[int64]numeric.Decimal, *web.Response) {
	producto, err := model.Query[models.Producto]().WhereEq("id", productoID).With("recetas").First(ctx)
	if err != nil {
		return nil, web.Fail(err)
	}
	if producto.SucursalID != merma.SucursalID {
		return nil, web.Invalid("producto_id", "Ese plato no es de la carta de esta sucursal.")
	}
	if len(producto.Recetas) == 0 {
		return nil, web.Invalid("producto_id", "Este plato no tiene receta: registra la merma de sus insumos.")
	}
	gasto := map[int64]numeric.Decimal{}
	for _, receta := range producto.Recetas {
		gasto[receta.InsumoID] = gasto[receta.InsumoID].Add(receta.Cantidad.Mul(merma.Cantidad)).Round(3)
	}
	merma.ProductoID, merma.Descripcion, merma.Unidad = &producto.ID, producto.Nombre, "und"

	return gasto, nil
}

// alcanza revisa, con el stock bloqueado, que haya de cada insumo lo que se pierde (y que el lote
// elegido lo tenga): una merma no deja el stock en negativo.
func alcanza(ctx context.Context, merma models.Merma, gasto map[int64]numeric.Decimal) (*web.Response, error) {
	ids := slices.Sorted(maps.Keys(gasto))
	hay, err := inventario.Existencias(ctx, merma.SucursalID, ids)
	if err != nil {
		return nil, err
	}
	insumos, err := model.Query[models.Insumo]().WhereIn("id", ids).OrderBy("nombre").Get(ctx)
	if err != nil {
		return nil, err
	}
	var faltan []string
	for _, insumo := range insumos {
		if hay[insumo.ID].Cmp(gasto[insumo.ID]) < 0 {
			faltan = append(faltan, fmt.Sprintf("%s %s de %s", ordenescompra.Cantidad(hay[insumo.ID]), insumo.Unidad, insumo.Nombre))
		}
	}
	if len(faltan) > 0 {
		return web.Invalid("cantidad", "No alcanza el stock: solo hay "+strings.Join(faltan, ", ")+"."), nil
	}

	if merma.LoteID == nil {
		return nil, nil
	}
	lote, err := model.Query[models.InsumoLote]().WhereEq("id", *merma.LoteID).LockForUpdate().First(ctx)
	if err != nil {
		return nil, err
	}
	if lote.Cantidad.Cmp(merma.Cantidad) < 0 {
		return web.Invalid("cantidad", fmt.Sprintf("El lote elegido solo tiene %s %s.", ordenescompra.Cantidad(lote.Cantidad), merma.Unidad)), nil
	}

	return nil, nil
}

// Sacar guarda la merma y saca del stock lo que se perdió: cada insumo como movimiento `merma` (del
// lote de la merma, si tiene; si no, del que vence antes) con su costo. Debe correr en una
// transacción, con el stock ya revisado.
func Sacar(ctx context.Context, merma *models.Merma, gasto map[int64]numeric.Decimal) ([]models.InventarioMovimiento, error) {
	if err := model.Create(ctx, merma); err != nil {
		return nil, err
	}

	ids := slices.Sorted(maps.Keys(gasto))
	insumos, err := model.Query[models.Insumo]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	costos := map[int64]numeric.Decimal{}
	for _, i := range insumos {
		costos[i.ID] = i.Costo
	}

	motivo := fmt.Sprintf("Merma #%d: %s", merma.ID, Motivos[merma.Motivo])
	if merma.ProductoID != nil {
		motivo += fmt.Sprintf(" (%s %s)", ordenescompra.Cantidad(merma.Cantidad), merma.Descripcion)
	}
	if merma.Nota != nil {
		motivo += " · " + *merma.Nota
	}
	if len(motivo) > 150 {
		motivo = motivo[:150]
	}
	motivo = strings.ToValidUTF8(motivo, "")
	cambios := make([]inventario.Cambio, len(ids))
	for i, id := range ids {
		cambios[i] = inventario.Cambio{InsumoID: id, Tipo: models.MovMerma, Cantidad: gasto[id].Neg(), Motivo: &motivo, LoteID: merma.LoteID}
	}
	hechos, err := inventario.Aplicar(ctx, merma.SucursalID, merma.UserID, cambios)
	if err != nil {
		return nil, err
	}

	var total numeric.Decimal
	items := make([]models.MermaItem, len(hechos))
	movimientos := make([]models.InventarioMovimiento, len(hechos))
	for i, h := range hechos {
		movimientos[i] = h.Movimiento
		costo := h.Costo(costos[ids[i]]).Round(2)
		total = total.Add(costo)
		items[i] = models.MermaItem{
			MermaID: merma.ID, InsumoID: ids[i], MovimientoID: &h.Movimiento.ID, Cantidad: gasto[ids[i]].Round(3), Costo: costo,
		}
	}
	if err := model.CreateMany(ctx, items); err != nil {
		return nil, err
	}

	return movimientos, model.Update(ctx, merma, db.Values{"costo": total.Round(2)})
}

// Detalle trae la merma con quién la registró, su lote y lo que salió de cada insumo.
func Detalle(ctx context.Context, id int64) (models.Merma, error) {
	return model.Query[models.Merma]().WhereEq("id", id).With("user", "lote", "items.insumo").First(ctx)
}

func Store(r *web.Request) *web.Response {
	merma, fail := Registrar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Merma registrada: S/ %s", merma.Costo.Round(2)))

	return web.Back()
}
