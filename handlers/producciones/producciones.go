// Package producciones registra las órdenes de producción de una sucursal: se elige un preparado y
// cuánto producir; sus ingredientes salen del stock de la sucursal según la receta y el preparado entra
// como un lote nuevo, al costo de lo gastado sobre lo que de verdad se obtuvo. Cualquier sucursal puede
// producir (la cocina central es la que lo hace a diario) y despacha a las demás con un traslado.
package producciones

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/preparados"
	"app/handlers/stock"
	"app/handlers/sucursalactiva"
	"app/handlers/traslados"
	"app/inventario"
	"app/models"
	"app/reglas"
)

type ProduccionForm struct {
	PreparadoID int64 `json:"preparado_id"`
	// Lo que se manda a producir: de ahí sale cuánto se gasta de cada ingrediente.
	Cantidad numeric.Decimal `json:"cantidad"`
	// Lo que se pierde al producir: no entra al stock, pero su costo lo absorbe lo producido.
	Merma   *numeric.Decimal `json:"merma"`
	VenceEn *date.Date       `json:"vence_en"`
	Codigo  *string          `json:"codigo"`
	Nota    *string          `json:"nota"`
}

func (f *ProduccionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PreparadoID, reglas.Requerido, model.Exists[models.Preparado]().Message("Ese preparado no existe.")).
			Label("preparado").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Merma, reglas.MinNumero(0), reglas.MaxNumero(9999999)).Label("merma").Invalid(reglas.NoEsNumero),
		rule.Field(&f.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Codigo, reglas.MaxTexto(40)).Label("lote"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

var errSinStock = errors.New("falta stock para producir")

// Producir lo comparten la web y la API.
func Producir(r *web.Request) (models.Produccion, *web.Response) {
	var produccion models.Produccion
	if err := auth.Authorize(r, models.Can("produccion.create")); err != nil {
		return produccion, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return produccion, fail
	}

	form, err := r.Validate[ProduccionForm]()
	if err != nil {
		return produccion, web.Fail(err)
	}
	preparado, err := preparados.Detalle(r, form.PreparadoID)
	if err != nil {
		return produccion, web.Fail(err)
	}
	produccion, fail = armar(form, preparado, sucursal.ID)
	if fail != nil {
		return produccion, fail
	}

	userID := models.CurrentUser(r).ID
	produccion.UserID = &userID
	err = db.Transaction(r, func(ctx context.Context) error {
		if fail, err = producir(ctx, &produccion, preparado, userID); err == nil && fail != nil {
			return errSinStock
		}

		return err
	})
	if fail != nil {
		return produccion, fail
	}
	if err != nil {
		return produccion, web.Fail(err)
	}

	produccion, err = Detalle(r, produccion.ID)
	if err != nil {
		return produccion, web.Fail(err)
	}

	return produccion, nil
}

// armar revisa lo que las reglas no alcanzan y deja la producción lista para registrarse.
func armar(form ProduccionForm, preparado models.Preparado, sucursalID int64) (models.Produccion, *web.Response) {
	produccion := models.Produccion{
		SucursalID: sucursalID, InsumoID: preparado.InsumoID, Rendimiento: preparado.Rendimiento,
		Cantidad: form.Cantidad.Round(3), Codigo: activos.Limpio(form.Codigo), Nota: activos.Limpio(form.Nota),
	}
	if produccion.Cantidad.Sign() <= 0 {
		return produccion, web.Invalid("cantidad", "La cantidad debe ser mayor que 0.")
	}
	if form.Merma != nil {
		produccion.Merma = form.Merma.Round(3)
	}
	if produccion.Merma.Cmp(produccion.Cantidad) >= 0 {
		return produccion, web.Invalid("merma", "La merma debe ser menor que lo que se produce.")
	}
	produccion.Producido = produccion.Cantidad.Sub(produccion.Merma).Round(3)

	if preparado.Insumo.Perecible && form.VenceEn == nil {
		return produccion, web.Invalid("vence_en", "Este preparado es perecible: indica su vencimiento.")
	}
	if form.VenceEn != nil && form.VenceEn.Before(date.Of(models.Ahora())) {
		return produccion, web.Invalid("vence_en", "Esa fecha ya pasó.")
	}
	produccion.VenceEn = form.VenceEn

	return produccion, nil
}

// producir gasta los ingredientes (si alguno no alcanza responde 422 y no mueve nada), ingresa el
// preparado al costo de lo gastado y deja ese costo como el del insumo: así lo toma el costo por plato.
func producir(ctx context.Context, produccion *models.Produccion, preparado models.Preparado, userID int64) (*web.Response, error) {
	ingredientes := gasto(preparado, produccion.Cantidad)
	if fail, err := alcanza(ctx, produccion.SucursalID, ingredientes); fail != nil || err != nil {
		return fail, err
	}
	if err := model.Create(ctx, produccion); err != nil {
		return nil, err
	}

	motivo := fmt.Sprintf("Producción #%d: %s", produccion.ID, preparado.Insumo.Nombre)
	cambios := make([]inventario.Cambio, len(ingredientes))
	for i, ing := range ingredientes {
		cambios[i] = inventario.Cambio{InsumoID: ing.InsumoID, Tipo: models.MovProduccion, Cantidad: ing.Cantidad.Neg(), Motivo: &motivo}
	}
	hechos, err := inventario.Aplicar(ctx, produccion.SucursalID, &userID, cambios)
	if err != nil {
		return nil, err
	}

	var total numeric.Decimal
	lineas := make([]models.ProduccionInsumo, len(ingredientes))
	for i, ing := range ingredientes {
		subtotal := hechos[i].Costo(ing.Insumo.Costo)
		total = total.Add(subtotal)
		lineas[i] = models.ProduccionInsumo{
			ProduccionID: produccion.ID, InsumoID: ing.InsumoID, Cantidad: ing.Cantidad,
			Costo: subtotal.Div(ing.Cantidad, 4), Subtotal: subtotal.Round(4),
		}
	}
	if len(lineas) > 0 {
		if err := model.CreateMany(ctx, lineas); err != nil {
			return nil, err
		}
	}
	unitario := total.Div(produccion.Producido, 4)

	if err := catalogo.Insumos.Asignar(ctx, produccion.SucursalID, produccion.InsumoID); err != nil {
		return nil, err
	}
	entrada := inventario.Cambio{
		InsumoID: produccion.InsumoID, Tipo: models.MovProduccion, Cantidad: produccion.Producido, Motivo: &motivo,
		VenceEn: produccion.VenceEn, Codigo: produccion.Codigo,
	}
	if unitario.Sign() > 0 {
		entrada.Costo = &unitario
	}
	movimientos, err := inventario.Mover(ctx, produccion.SucursalID, &userID, []inventario.Cambio{entrada})
	if err != nil {
		return nil, err
	}

	if unitario.Sign() > 0 {
		if err := model.Update(ctx, preparado.Insumo, db.Values{"costo": unitario}); err != nil {
			return nil, err
		}
	}

	return nil, model.Update(ctx, produccion, db.Values{
		"costo_total": total.Round(4), "costo_unitario": unitario, "lote_id": movimientos[0].LoteID,
	})
}

// gasto es cuánto de cada ingrediente lleva producir esa cantidad: la receta es de una tanda que rinde
// el rendimiento del preparado. Va en orden de insumo, como se bloquea el stock.
func gasto(preparado models.Preparado, cantidad numeric.Decimal) []models.PreparadoIngrediente {
	ingredientes := make([]models.PreparadoIngrediente, 0, len(preparado.Ingredientes))
	for _, ing := range preparado.Ingredientes {
		ing.Cantidad = ing.Cantidad.Mul(cantidad).Div(preparado.Rendimiento, 3)
		if ing.Cantidad.Sign() > 0 {
			ingredientes = append(ingredientes, ing)
		}
	}
	slices.SortFunc(ingredientes, func(a, b models.PreparadoIngrediente) int { return cmp.Compare(a.InsumoID, b.InsumoID) })

	return ingredientes
}

// alcanza revisa, con el stock bloqueado, que haya de cada ingrediente lo que se va a gastar.
func alcanza(ctx context.Context, sucursalID int64, ingredientes []models.PreparadoIngrediente) (*web.Response, error) {
	ids := make([]int64, len(ingredientes))
	for i, ing := range ingredientes {
		ids[i] = ing.InsumoID
	}
	hay, err := inventario.Existencias(ctx, sucursalID, ids)
	if err != nil {
		return nil, err
	}

	var faltan []string
	for _, ing := range ingredientes {
		if hay[ing.InsumoID].Cmp(ing.Cantidad) < 0 {
			faltan = append(faltan, fmt.Sprintf("%s (hay %s, se necesitan %s %s)",
				ing.Insumo.Nombre, traslados.Cantidad(hay[ing.InsumoID]), traslados.Cantidad(ing.Cantidad), ing.Insumo.Unidad))
		}
	}
	if len(faltan) > 0 {
		return web.Invalid("cantidad", "Falta stock de "+strings.Join(faltan, ", ")+"."), nil
	}

	return nil, nil
}

// Detalle trae la producción con su preparado, quién la hizo y lo que gastó.
func Detalle(ctx context.Context, id int64) (models.Produccion, error) {
	return model.Query[models.Produccion]().WhereEq("id", id).With("insumo", "user", "insumos.insumo").First(ctx)
}

// DelUsuario trae la producción de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Produccion, *web.Response) {
	produccion, err := model.FromRoute[models.Produccion](r, "produccion")
	if err != nil {
		return produccion, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(produccion.SucursalID) {
		return produccion, web.Abort(http.StatusNotFound)
	}

	return produccion, nil
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Produccion, error) {
	return model.Query[models.Produccion]().
		WhereEq("sucursal_id", sucursalID).
		With("insumo", "user", "insumos.insumo").
		OrderByDesc("id").
		Limit(300).
		Get(ctx)
}

// Listar autoriza y trae las producciones de la sucursal de la ruta; lo comparten la web y la API.
func Listar(r *web.Request) (models.Sucursal, []models.Produccion, *web.Response) {
	if err := auth.Authorize(r, models.Can("produccion.list")); err != nil {
		return models.Sucursal{}, nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, nil, fail
	}
	lista, err := Listado(r, sucursal.ID)
	if err != nil {
		return sucursal, nil, web.Fail(err)
	}

	return sucursal, lista, nil
}

// Index lleva a la producción de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("produccion.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "producciones.show")
}

func Show(r *web.Request) *web.Response {
	sucursal, lista, fail := Listar(r)
	if fail != nil {
		return fail
	}

	var (
		sucursales []models.Sucursal
		recetas    []models.Preparado
		insumos    []models.Insumo
		filas      []stock.Fila
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			recetas, err = preparados.Todos(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			filas, err = stock.DeSucursal(ctx, sucursal.ID)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	existencias := make(map[int64]numeric.Decimal, len(filas))
	for _, f := range filas {
		existencias[f.ID] = f.Cantidad
	}
	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Produccion/Index", inertia.Props{
		"sucursal":     sucursal,
		"sucursales":   sucursales,
		"producciones": lista,
		"preparados":   recetas,
		"insumos":      insumos,
		"existencias":  existencias,
		"hoy":          date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	produccion, fail := Producir(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Producción #%d: entraron %s %s de %s", produccion.ID,
		traslados.Cantidad(produccion.Producido), produccion.Insumo.Unidad, produccion.Insumo.Nombre))

	return web.Back()
}
