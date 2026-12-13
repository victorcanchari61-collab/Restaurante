// Package ordencomprarecepciones registra lo que de una orden de compra llegó a una sucursal. Cada
// recepción es una compra de esa sucursal con la factura (o guía) del proveedor: los insumos entran a
// su stock como lotes y, a crédito, la deuda va a cuentas por pagar con su detracción o retención.
package ordencomprarecepciones

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/bancos"
	"app/handlers/compras"
	"app/handlers/ordenescompra"
	"app/models"
	"app/reglas"
)

// RecepcionForm es lo que llegó a la sucursal y el comprobante del proveedor, con los mismos campos
// de pago y tributos que una compra.
type RecepcionForm struct {
	SucursalID           int64            `json:"sucursal_id"`
	TipoDoc              string           `json:"tipo_doc"`
	Numero               *string          `json:"numero"`
	Fecha                *date.Date       `json:"fecha"`
	Condicion            string           `json:"condicion"`
	VenceEn              *date.Date       `json:"vence_en"`
	Metodo               *string          `json:"metodo"`
	DesdeCaja            bool             `json:"desde_caja"`
	CuentaID             *int64           `json:"cuenta_id"`
	Operacion            *string          `json:"operacion"`
	Pagos                []bancos.Parte   `json:"pagos"`
	Nota                 *string          `json:"nota"`
	IGV                  *numeric.Decimal `json:"igv"`
	DetraccionCodigo     *string          `json:"detraccion_codigo"`
	DetraccionPorcentaje *numeric.Decimal `json:"detraccion_porcentaje"`
	Items                []RecibidoForm   `json:"items"`
}

func (f *RecepcionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SucursalID, reglas.Requerido, model.Exists[models.Sucursal]().Message("Esa sucursal no existe.")).
			Label("sucursal").Invalid(reglas.NoEsNumero),
		rule.Field(&f.TipoDoc, reglas.Requerido, reglas.Opcion(models.DocsCompra...)).Label("comprobante"),
		rule.Field(&f.Numero, rule.When(f.TipoDoc == "factura", reglas.Requerido), reglas.MaxTexto(30)).Label("número"),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Condicion, reglas.Requerido, reglas.Opcion(models.CondicionesCompra...)).Label("condición"),
		rule.Field(&f.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Metodo,
			rule.When(f.Condicion == models.CompraContado && len(f.Pagos) == 0, reglas.Requerido),
			reglas.Opcion(models.MetodosPago...),
		).Label("método de pago"),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&f.Nota, reglas.MaxTexto(200)).Label("nota"),
		rule.Field(&f.IGV, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("IGV").Invalid(reglas.NoEsNumero),
		rule.Field(&f.DetraccionCodigo, reglas.Formato(`^\d{3}$`, "Elige un código de detracción.")).Label("detracción"),
		rule.Field(&f.DetraccionPorcentaje, reglas.MinNumero(0), reglas.MaxNumero(100)).
			Label("porcentaje de detracción").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Items,
			rule.Required.Message("Indica qué llegó."),
			rule.Max(100).Message("Registra como máximo :max ítems por recepción."),
		).Label("items"),
	)
}

// RecibidoForm es cuánto llegó de un destino de la orden (un insumo para esta sucursal), con su lote.
// Sin costo, vale el precio de la orden.
type RecibidoForm struct {
	DestinoID int64            `json:"destino_id"`
	Cantidad  numeric.Decimal  `json:"cantidad"`
	Costo     *numeric.Decimal `json:"costo"`
	VenceEn   *date.Date       `json:"vence_en"`
	Codigo    *string          `json:"codigo"`
}

func (i *RecibidoForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.DestinoID, reglas.Requerido).Label("ítem").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(9999999)).Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&i.Codigo, reglas.MaxTexto(40)).Label("lote"),
	)
}

// recibido es una línea ya revisada: el destino que atiende y la línea de la compra.
type recibido struct {
	destino models.OrdenCompraDestino
	linea   compras.Linea
}

// Recibir registra la recepción como una compra de la sucursal; lo comparten la web y la API.
func Recibir(r *web.Request) (models.OrdenCompra, *web.Response) {
	if err := auth.Authorize(r, models.Can("ordencompra.recibir")); err != nil {
		return models.OrdenCompra{}, web.Fail(err)
	}

	orden, fail := ordenescompra.DelUsuario(r)
	if fail != nil {
		return orden, fail
	}
	if !orden.PorRecibir() {
		return orden, web.Invalid("orden", "Solo se recibe una orden enviada al proveedor que aún espera mercadería.")
	}

	form, err := r.Validate[RecepcionForm]()
	if err != nil {
		return orden, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(form.SucursalID) {
		return orden, web.Invalid("sucursal_id", "No recibes mercadería en esa sucursal.")
	}

	lineas, fail := revisar(r, orden.ID, form)
	if fail != nil {
		return orden, fail
	}

	documento := compraDe(orden, form)
	fecha, contado, fail := compras.Documento(r, documento)
	if fail != nil {
		return orden, fail
	}
	deCompra := make([]compras.Linea, len(lineas))
	for i, l := range lineas {
		deCompra[i] = l.linea
	}
	compra, fail := compras.Nueva(r, form.SucursalID, documento, fecha, deCompra)
	if fail != nil {
		return orden, fail
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		bloqueada, err := ordenescompra.Bloqueada(ctx, orden.ID)
		if err != nil {
			return err
		}
		if !bloqueada.PorRecibir() {
			fail = web.Invalid("orden", "Solo se recibe una orden enviada al proveedor que aún espera mercadería.")
			return errNoRecibe
		}
		if fail, err = alcanzan(ctx, lineas); fail != nil || err != nil {
			return errors.Join(err, errNoRecibe)
		}

		insumos := make([]int64, len(lineas))
		for i, l := range lineas {
			insumos[i] = *l.linea.Item.InsumoID
		}
		if err := catalogo.Insumos.Asignar(ctx, form.SucursalID, insumos...); err != nil {
			return err
		}
		if err := catalogo.Proveedores.Asignar(ctx, form.SucursalID, orden.ProveedorID); err != nil {
			return err
		}
		if err := compras.Registrar(ctx, &compra, deCompra, contado, userID, fmt.Sprintf("OC #%d", orden.ID)); err != nil {
			return err
		}

		recepcion := models.OrdenCompraRecepcion{OrdenCompraID: orden.ID, SucursalID: form.SucursalID, CompraID: compra.ID, UserID: &userID}
		if err := model.Create(ctx, &recepcion); err != nil {
			return err
		}
		items := make([]models.OrdenCompraRecepcionItem, len(lineas))
		for i, l := range lineas {
			items[i] = models.OrdenCompraRecepcionItem{
				OrdenCompraRecepcionID: recepcion.ID, OrdenCompraDestinoID: l.destino.ID, Cantidad: l.linea.Item.Cantidad,
			}
		}
		if err := model.CreateMany(ctx, items); err != nil {
			return err
		}

		return ordenescompra.Recalcular(ctx, orden.ID)
	})
	if fail != nil {
		return orden, fail
	}
	if fail := bancos.ErrorDeFuente(err); fail != nil {
		return orden, fail
	}
	if err != nil {
		return orden, web.Fail(err)
	}

	orden, err = ordenescompra.Detalle(r, orden.ID)
	if err != nil {
		return orden, web.Fail(err)
	}

	return orden, nil
}

// errNoRecibe deshace la recepción cuando, ya con la orden bloqueada, no se puede registrar.
var errNoRecibe = errors.New("la recepción no se puede registrar")

// revisar arma las líneas: cada destino de la orden para la sucursal, una sola vez, sin pasar de lo
// que falta llegar; los perecibles con vencimiento futuro. Lo que llega en cero no se registra.
func revisar(ctx context.Context, ordenID int64, form RecepcionForm) ([]recibido, *web.Response) {
	items, err := model.Query[models.OrdenCompraItem]().WhereEq("orden_compra_id", ordenID).With("insumo", "destinos").Get(ctx)
	if err != nil {
		return nil, web.Fail(err)
	}
	type destino struct {
		item    models.OrdenCompraItem
		destino models.OrdenCompraDestino
	}
	destinos := map[int64]destino{}
	for _, item := range items {
		for _, d := range item.Destinos {
			if d.SucursalID == form.SucursalID {
				destinos[d.ID] = destino{item, d}
			}
		}
	}
	if len(destinos) == 0 {
		return nil, web.Invalid("sucursal_id", "Esta orden no lleva nada a esa sucursal.")
	}

	hoy := date.Of(models.Ahora())
	var invalidos validation.Errors
	var lineas []recibido
	vistos := map[int64]bool{}
	for n, f := range form.Items {
		campo := fmt.Sprintf("items.%d.", n)
		d, ok := destinos[f.DestinoID]
		switch {
		case !ok:
			invalidos.Add(campo+"destino_id", "Este ítem no va a esta sucursal.")
			continue
		case vistos[f.DestinoID]:
			invalidos.Add(campo+"destino_id", "Este ítem ya está en la recepción.")
			continue
		}
		vistos[f.DestinoID] = true
		cantidad := f.Cantidad.Round(3)
		if cantidad.Sign() <= 0 {
			continue
		}
		if falta := d.destino.Pendiente(); cantidad.Cmp(falta) > 0 {
			invalidos.Add(campo+"cantidad", fmt.Sprintf("Solo falta recibir %s %s.", ordenescompra.Cantidad(falta), d.item.Unidad))
		}
		if d.item.Insumo != nil && d.item.Insumo.Perecible && f.VenceEn == nil {
			invalidos.Add(campo+"vence_en", "Es perecible: indica su vencimiento.")
		}
		if f.VenceEn != nil && f.VenceEn.Before(hoy) {
			invalidos.Add(campo+"vence_en", "Esa fecha ya pasó.")
		}

		costo := d.item.Costo
		if f.Costo != nil {
			costo = *f.Costo
		}
		insumoID := d.item.InsumoID
		lineas = append(lineas, recibido{destino: d.destino, linea: compras.Linea{
			Item: models.CompraItem{
				InsumoID: &insumoID, Descripcion: d.item.Descripcion, Unidad: d.item.Unidad, Cantidad: cantidad, Costo: costo,
			},
			VenceEn: f.VenceEn,
			Codigo:  activos.Limpio(f.Codigo),
		}})
	}
	if len(invalidos) > 0 {
		return nil, web.InvalidErrors(invalidos)
	}
	if len(lineas) == 0 {
		return nil, web.Invalid("items", "Indica qué llegó.")
	}

	return lineas, nil
}

// alcanzan vuelve a revisar, con los destinos bloqueados, que nada pase de lo que falta: otra
// recepción pudo registrarse mientras tanto.
func alcanzan(ctx context.Context, lineas []recibido) (*web.Response, error) {
	ids := make([]int64, len(lineas))
	for i, l := range lineas {
		ids[i] = l.destino.ID
	}
	actuales, err := model.Query[models.OrdenCompraDestino]().WhereIn("id", ids).OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return nil, err
	}
	for n, l := range lineas {
		i := slices.IndexFunc(actuales, func(d models.OrdenCompraDestino) bool { return d.ID == l.destino.ID })
		if i < 0 || l.linea.Item.Cantidad.Cmp(actuales[i].Pendiente()) > 0 {
			return web.Invalid(fmt.Sprintf("items.%d.cantidad", n), "Ya se recibió parte de esto: revisa lo que falta."), nil
		}
	}

	return nil, nil
}

// compraDe es el formulario de la compra de la recepción: el proveedor de la orden y el comprobante
// que trajo. La nota dice de qué orden viene.
func compraDe(orden models.OrdenCompra, form RecepcionForm) compras.CompraForm {
	nota := fmt.Sprintf("Orden de compra #%d", orden.ID)
	if extra := activos.Limpio(form.Nota); extra != nil {
		nota += " · " + *extra
	}
	proveedor := orden.ProveedorID

	return compras.CompraForm{
		ProveedorID:          &proveedor,
		TipoDoc:              form.TipoDoc,
		Numero:               form.Numero,
		Fecha:                form.Fecha,
		Condicion:            form.Condicion,
		VenceEn:              form.VenceEn,
		Metodo:               form.Metodo,
		DesdeCaja:            form.DesdeCaja,
		CuentaID:             form.CuentaID,
		Operacion:            form.Operacion,
		Pagos:                form.Pagos,
		Nota:                 &nota,
		IGV:                  form.IGV,
		DetraccionCodigo:     form.DetraccionCodigo,
		DetraccionPorcentaje: form.DetraccionPorcentaje,
	}
}

func Store(r *web.Request) *web.Response {
	orden, fail := Recibir(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Recepción de la orden #%d registrada", orden.ID))

	return web.Back()
}
