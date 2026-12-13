// Package compras registra lo que una sucursal compra a sus proveedores: los insumos entran al
// stock como lotes, los bienes a Activos fijos y lo que no se paga al contado queda como deuda.
package compras

import (
	"context"
	"fmt"
	"net/http"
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
	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/comprobantes"
	"app/handlers/detracciones"
	"app/handlers/sucursalactiva"
	"app/inventario"
	"app/models"
	"app/reglas"
)

type CompraForm struct {
	ProveedorID *int64     `json:"proveedor_id"`
	TipoDoc     string     `json:"tipo_doc"`
	Numero      *string    `json:"numero"`
	Fecha       *date.Date `json:"fecha"`
	Condicion   string     `json:"condicion"`
	VenceEn     *date.Date `json:"vence_en"`
	Metodo      *string    `json:"metodo"`
	DesdeCaja   bool       `json:"desde_caja"`
	CuentaID    *int64     `json:"cuenta_id"`
	Operacion   *string    `json:"operacion"`
	// Al contado puede pagarse en partes (efectivo y transferencia) que sumen el total.
	Pagos []bancos.Parte `json:"pagos"`
	Nota  *string        `json:"nota"`
	Items []ItemForm     `json:"items"`
	// El IGV de la factura (para el Registro de Compras); sin él se calcula con la tasa general.
	IGV *numeric.Decimal `json:"igv"`
	// Si la operación está sujeta a detracción: el código del catálogo y, si difiere, su porcentaje.
	DetraccionCodigo     *string          `json:"detraccion_codigo"`
	DetraccionPorcentaje *numeric.Decimal `json:"detraccion_porcentaje"`
}

func (f *CompraForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProveedorID,
			rule.When(f.Condicion == models.CompraCredito, reglas.Requerido),
			model.Exists[models.Proveedor]().Message("Ese proveedor no existe."),
		).Label("proveedor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.TipoDoc, reglas.Requerido, reglas.Opcion(models.DocsCompra...)).Label("comprobante"),
		rule.Field(&f.Numero,
			rule.When(f.TipoDoc == "factura", reglas.Requerido),
			reglas.MaxTexto(30),
		).Label("número"),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Condicion, reglas.Requerido, reglas.Opcion(models.CondicionesCompra...)).Label("condición"),
		rule.Field(&f.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Metodo,
			rule.When(f.Condicion == models.CompraContado && len(f.Pagos) == 0, reglas.Requerido),
			reglas.Opcion(models.MetodosPago...),
		).Label("método de pago"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&f.IGV, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("IGV").Invalid(reglas.NoEsNumero),
		rule.Field(&f.DetraccionCodigo, reglas.Formato(`^\d{3}$`, "Elige un código de detracción.")).Label("detracción"),
		rule.Field(&f.DetraccionPorcentaje, reglas.MinNumero(0), reglas.MaxNumero(100)).
			Label("porcentaje de detracción").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Items,
			rule.Required.Message("Agrega al menos un ítem."),
			rule.Max(80).Message("Registra como máximo :max ítems por compra."),
		).Label("items"),
	)
}

// ItemForm es un insumo del catálogo (InsumoID) o, sin él, un bien que entra a Activos fijos.
type ItemForm struct {
	InsumoID    *int64          `json:"insumo_id"`
	Descripcion *string         `json:"descripcion"`
	Unidad      *string         `json:"unidad"`
	Cantidad    numeric.Decimal `json:"cantidad"`
	Costo       numeric.Decimal `json:"costo"`
	VenceEn     *date.Date      `json:"vence_en"`
	Codigo      *string         `json:"codigo"`
}

func (i *ItemForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.InsumoID, model.Exists[models.Insumo]().Message("Este insumo no existe.")).
			Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Descripcion, rule.When(i.InsumoID == nil, reglas.Requerido), reglas.MaxTexto(150)).Label("descripción"),
		rule.Field(&i.Unidad, reglas.Opcion(models.Unidades...)).Label("unidad"),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&i.Codigo, reglas.MaxTexto(40)).Label("lote"),
	)
}

// Linea es un ítem por registrar, con el lote que abre si es un insumo.
type Linea struct {
	Item    models.CompraItem
	VenceEn *date.Date
	Codigo  *string
}

// Pago es una parte de lo que se paga de una compra: con qué método y de dónde sale.
type Pago = bancos.Parte

// Registrar guarda la compra y sus ítems: los insumos entran al stock como lotes (y su costo pasa
// a ser el último pagado) y los bienes se dan de alta en Activos fijos. Si es al contado, se paga
// entera con las partes de contado, que deben sumar el total (o bancos.NoCuadran; una sola parte sin
// monto se lleva todo). Con detracción o retención, al contado se paga solo el neto del proveedor.
// Debe correr en una transacción. origen se agrega al motivo del kardex.
func Registrar(ctx context.Context, compra *models.Compra, lineas []Linea, contado []Pago, userID int64, origen string) error {
	compra.Total = Totalizar(lineas)
	compra.Pagado = numeric.Decimal{}
	compra.Estado = models.CompraRegistrada
	compra.UserID = &userID
	if err := model.Create(ctx, compra); err != nil {
		return err
	}

	motivo := fmt.Sprintf("Compra #%d", compra.ID)
	if origen != "" {
		motivo += " · " + origen
	}
	var cambios []inventario.Cambio
	var conInsumo []int
	for n := range lineas {
		l := &lineas[n]
		l.Item.CompraID = compra.ID
		if l.Item.InsumoID == nil {
			activo, err := altaDeBien(ctx, *compra, l.Item, userID, motivo)
			if err != nil {
				return err
			}
			l.Item.ActivoID = &activo.ID
			continue
		}
		costo := l.Item.Costo
		cambios = append(cambios, inventario.Cambio{
			InsumoID: *l.Item.InsumoID,
			Tipo:     models.MovEntrada,
			Cantidad: l.Item.Cantidad,
			Motivo:   &motivo,
			VenceEn:  l.VenceEn,
			Codigo:   l.Codigo,
			Costo:    &costo,
		})
		conInsumo = append(conInsumo, n)
		if costo.Sign() > 0 {
			_, err := db.Table("insumos").WhereEq("id", *l.Item.InsumoID).Update(ctx, db.Values{"costo": costo})
			if err != nil {
				return err
			}
		}
	}

	movimientos, err := inventario.Mover(ctx, compra.SucursalID, &userID, cambios)
	if err != nil {
		return err
	}
	for k, n := range conInsumo {
		lineas[n].Item.LoteID = movimientos[k].LoteID
	}

	items := make([]models.CompraItem, len(lineas))
	for n, l := range lineas {
		items[n] = l.Item
	}
	if err := model.CreateMany(ctx, items); err != nil {
		return err
	}
	compra.Items = items

	neto := compra.Neto()
	if len(contado) == 0 || neto.Sign() <= 0 {
		return nil
	}
	if contado, err = bancos.Completar(contado, neto); err != nil {
		return err
	}
	for _, p := range contado {
		if _, err := Pagar(ctx, compra, p, p.Monto, userID, nil); err != nil {
			return err
		}
	}

	return nil
}

// Totalizar redondea cantidades y costos de los ítems, saca sus subtotales y devuelve el total.
func Totalizar(lineas []Linea) numeric.Decimal {
	total := numeric.Decimal{}
	for n := range lineas {
		item := &lineas[n].Item
		item.Cantidad = item.Cantidad.Round(3)
		item.Costo = item.Costo.Round(4)
		item.Subtotal = item.Cantidad.Mul(item.Costo).Round(2)
		total = total.Add(item.Subtotal)
	}

	return total
}

// altaDeBien registra en Activos fijos el bien comprado; la cantidad se redondea a unidades.
func altaDeBien(ctx context.Context, compra models.Compra, item models.CompraItem, userID int64, motivo string) (models.Activo, error) {
	cantidad := int(item.Cantidad.Round(0).Float64())
	if cantidad < 1 {
		cantidad = 1
	}
	fecha := compra.Fecha
	activo := models.Activo{
		SucursalID:          compra.SucursalID,
		Nombre:              item.Descripcion,
		Categoria:           "otro",
		Cantidad:            cantidad,
		Estado:              models.ActivoBueno,
		CompradoEn:          &fecha,
		RequerimientoItemID: item.RequerimientoItemID,
	}
	if item.Costo.Sign() > 0 {
		c := item.Costo.Round(2)
		activo.Costo = &c
	}
	err := activos.Alta(ctx, &activo, &userID, "Comprado: "+motivo)

	return activo, err
}

// Pagar abona a la compra. Si el efectivo sale de la caja, se registra el egreso en la caja abierta
// de la sucursal. Debe correr en una transacción.
func Pagar(ctx context.Context, compra *models.Compra, fuente Pago, monto numeric.Decimal,
	userID int64, nota *string) (models.CompraPago, error) {
	pago := models.CompraPago{CompraID: compra.ID, UserID: &userID, Metodo: fuente.Metodo, Monto: monto.Round(2), Nota: nota}
	concepto, err := conceptoDePago(ctx, *compra)
	if err != nil {
		return pago, err
	}
	if fuente.CuentaID != nil {
		mov, err := bancos.Salida(ctx, *fuente.CuentaID, models.OrigenCompra, pago.Monto, concepto, fuente.Operacion, userID)
		if err != nil {
			return pago, err
		}
		pago.CuentaMovimientoID = &mov
	}
	if fuente.DesdeCaja {
		egreso, err := cajas.Egreso(ctx, compra.SucursalID, userID, pago.Monto, concepto)
		if err != nil {
			return pago, err
		}
		pago.CajaMovimientoID = &egreso
	}
	if err := model.Create(ctx, &pago); err != nil {
		return pago, err
	}

	return pago, model.Update(ctx, compra, db.Values{"pagado": compra.Pagado.Add(pago.Monto).Round(2)})
}

func conceptoDePago(ctx context.Context, compra models.Compra) (string, error) {
	concepto := fmt.Sprintf("Pago compra #%d", compra.ID)
	if compra.ProveedorID == nil {
		return concepto, nil
	}
	proveedor, err := model.Query[models.Proveedor]().WhereEq("id", *compra.ProveedorID).First(ctx)
	if err != nil {
		return "", err
	}

	return concepto + " · " + proveedor.RazonSocial, nil
}

// Lineas valida los ítems contra el catálogo (insumos asignados a la sucursal, perecibles con
// vencimiento futuro) y los convierte.
func Lineas(ctx context.Context, sucursalID int64, items []ItemForm, hoy date.Date) ([]Linea, validation.Errors, error) {
	ids := []int64{}
	for _, i := range items {
		if i.InsumoID != nil {
			ids = append(ids, *i.InsumoID)
		}
	}
	porID := map[int64]models.Insumo{}
	if len(ids) > 0 {
		insumos, err := model.Query[models.Insumo]().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return nil, nil, err
		}
		for _, i := range insumos {
			porID[i.ID] = i
		}
	}
	asignados, err := catalogo.Insumos.Asignados(ctx, sucursalID, ids)
	if err != nil {
		return nil, nil, err
	}

	var invalidos validation.Errors
	lineas := make([]Linea, 0, len(items))
	for n, i := range items {
		if i.Cantidad.Sign() <= 0 {
			invalidos.Add(fmt.Sprintf("items.%d.cantidad", n), "La cantidad debe ser mayor que 0.")
		}
		item := models.CompraItem{InsumoID: i.InsumoID, Cantidad: i.Cantidad, Costo: i.Costo, Unidad: "und"}
		if i.Unidad != nil {
			item.Unidad = *i.Unidad
		}
		if i.InsumoID != nil {
			if !asignados[*i.InsumoID] {
				invalidos.Add(fmt.Sprintf("items.%d.insumo_id", n), catalogo.Insumos.NoAsignado())
			}
			insumo := porID[*i.InsumoID]
			item.Descripcion = insumo.Nombre
			item.Unidad = insumo.Unidad
			if insumo.Perecible && i.VenceEn == nil {
				invalidos.Add(fmt.Sprintf("items.%d.vence_en", n), "Es perecible: indica su vencimiento.")
			}
		} else if i.Descripcion != nil {
			item.Descripcion = strings.TrimSpace(*i.Descripcion)
		}
		if i.VenceEn != nil && i.VenceEn.Before(hoy) {
			invalidos.Add(fmt.Sprintf("items.%d.vence_en", n), "Esa fecha ya pasó.")
		}
		lineas = append(lineas, Linea{Item: item, VenceEn: i.VenceEn, Codigo: activos.Limpio(i.Codigo)})
	}

	return lineas, invalidos, nil
}

// DelUsuario trae la compra de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Compra, *web.Response) {
	compra, err := model.FromRoute[models.Compra](r, "compra")
	if err != nil {
		return compra, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(compra.SucursalID) {
		return compra, web.Abort(http.StatusNotFound)
	}

	return compra, nil
}

// Crear lo comparten la web y la API.
func Crear(r *web.Request) (models.Compra, *web.Response) {
	var compra models.Compra
	if err := auth.Authorize(r, models.Can("compra.create")); err != nil {
		return compra, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return compra, fail
	}

	form, err := r.Validate[CompraForm]()
	if err != nil {
		return compra, web.Fail(err)
	}

	fecha, contado, fail := Documento(r, form)
	if fail != nil {
		return compra, fail
	}

	if fail := catalogo.Proveedores.Revisar(r, sucursal.ID, form.ProveedorID, "proveedor_id"); fail != nil {
		return compra, fail
	}

	lineas, invalidos, err := Lineas(r, sucursal.ID, form.Items, date.Of(models.Ahora()))
	if err != nil {
		return compra, web.Fail(err)
	}
	if len(invalidos) > 0 {
		return compra, web.InvalidErrors(invalidos)
	}

	compra, fail = Nueva(r, sucursal.ID, form, fecha, lineas)
	if fail != nil {
		return compra, fail
	}
	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		return Registrar(ctx, &compra, lineas, contado, userID, "")
	})
	if fail := bancos.ErrorDeFuente(err); fail != nil {
		return compra, fail
	}
	if err != nil {
		return compra, web.Fail(err)
	}

	return compra, nil
}

// Documento revisa el comprobante y el pago de una compra (fecha no futura, de dónde sale lo que se
// paga al contado, número no repetido para el proveedor) y devuelve su fecha y las partes de contado.
// Lo usan también las recepciones de una orden de compra.
func Documento(r *web.Request, form CompraForm) (date.Date, []Pago, *web.Response) {
	hoy := date.Of(models.Ahora())
	fecha := hoy
	if form.Fecha != nil {
		fecha = *form.Fecha
	}
	if hoy.Before(fecha) {
		return fecha, nil, web.Invalid("fecha", "La fecha no puede ser futura.")
	}
	if (form.DesdeCaja || form.CuentaID != nil) && (form.Condicion != models.CompraContado || form.Metodo == nil) {
		return fecha, nil, web.Invalid("desde_caja", "Solo el pago al contado sale de la caja o de una cuenta.")
	}
	if len(form.Pagos) > 0 && form.Condicion != models.CompraContado {
		return fecha, nil, web.Invalid("pagos", "Solo el pago al contado se divide en partes.")
	}
	var contado []Pago
	if form.Condicion == models.CompraContado {
		unica := Pago{DesdeCaja: form.DesdeCaja, CuentaID: form.CuentaID, Operacion: form.Operacion}
		if form.Metodo != nil {
			unica.Metodo = *form.Metodo
		}
		var fail *web.Response
		if contado, fail = bancos.Partes(r, form.Pagos, unica); fail != nil {
			return fecha, nil, fail
		}
	}

	numero := activos.Limpio(form.Numero)
	if numero != nil && form.ProveedorID != nil {
		repetida, err := model.Query[models.Compra]().
			WhereEq("proveedor_id", *form.ProveedorID).WhereEq("tipo_doc", form.TipoDoc).
			WhereEq("numero", strings.ToUpper(*numero)).WhereEq("estado", models.CompraRegistrada).Exists(r)
		if err != nil {
			return fecha, nil, web.Fail(err)
		}
		if repetida {
			return fecha, nil, web.Invalid("numero", "Ese comprobante de este proveedor ya está registrado.")
		}
	}

	return fecha, contado, nil
}

// Nueva arma la compra de la sucursal con sus líneas ya revisadas: total, IGV, detracción, retención y,
// a crédito, cuándo vence. Aún no la guarda: eso lo hace Registrar.
func Nueva(ctx context.Context, sucursalID int64, form CompraForm, fecha date.Date, lineas []Linea) (models.Compra, *web.Response) {
	compra := models.CompraDe(sucursalID, form.ProveedorID, form.TipoDoc, activos.Limpio(form.Numero), fecha, form.Condicion,
		activos.Limpio(form.Nota))
	compra.Total = Totalizar(lineas)
	if fail, err := Tributos(ctx, &compra, form); err != nil || fail != nil {
		if err != nil {
			return compra, web.Fail(err)
		}
		return compra, fail
	}
	if form.Condicion == models.CompraCredito {
		vence, err := venceCredito(ctx, form.VenceEn, form.ProveedorID, fecha)
		if err != nil {
			return compra, web.Fail(err)
		}
		compra.VenceEn = vence
	}

	return compra, nil
}

// venceCredito es la fecha dada o, sin ella, la fecha de compra más los días de crédito del proveedor.
func venceCredito(ctx context.Context, dada *date.Date, proveedorID *int64, fecha date.Date) (*date.Date, error) {
	if dada != nil {
		return dada, nil
	}
	if proveedorID == nil {
		return nil, nil
	}
	proveedor, err := model.Query[models.Proveedor]().WhereEq("id", *proveedorID).First(ctx)
	if err != nil {
		return nil, err
	}
	vence := fecha.AddDays(proveedor.DiasCredito)

	return &vence, nil
}

// Totales es lo comprado (registrado, no anulado) entre esas fechas en cada una de esas sucursales.
func Totales(ctx context.Context, ids []int64, desde, hasta string) (map[int64]numeric.Decimal, error) {
	type suma struct {
		SucursalID int64
		Total      numeric.Decimal
	}
	sumas, err := db.Table("compras").Select("sucursal_id").SelectRaw("sum(total) as total").
		WhereIn("sucursal_id", ids).WhereEq("estado", models.CompraRegistrada).
		WhereGe("fecha", desde).WhereLe("fecha", hasta).GroupBy("sucursal_id").Get[suma](ctx)
	totales := make(map[int64]numeric.Decimal, len(sumas))
	for _, s := range sumas {
		totales[s.SucursalID] = s.Total.Round(2)
	}

	return totales, err
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Compra, error) {
	return model.Query[models.Compra]().
		WhereEq("sucursal_id", sucursalID).
		With("proveedor", "user", "items", "pagos.user").
		OrderByDesc("fecha").OrderByDesc("id").
		Limit(500).
		Get(ctx)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("compra.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "compras.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("compra.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		compras     []models.Compra
		sucursales  []models.Sucursal
		proveedores []models.Proveedor
		insumos     []models.Insumo
		caja        *models.Caja
		codigos     []models.DetraccionCodigo
		emisor      *models.Emisor
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			compras, err = Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			proveedores, err = model.Query[models.Proveedor]().WhereIn("id", catalogo.Proveedores.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("razon_social").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().WhereIn("id", catalogo.Insumos.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			caja, err = cajas.Abierta(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			codigos, err = detracciones.Activos(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			emisor, err = comprobantes.EmisorActual(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	cuentas, err := bancos.Activas(r)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Compras/Index", inertia.Props{
		"sucursal":     sucursal,
		"sucursales":   sucursales,
		"compras":      compras,
		"proveedores":  proveedores,
		"insumos":      insumos,
		"caja_abierta": caja != nil,
		"cuentas":      cuentas,
		"unidades":     models.Unidades,
		"metodos":      models.MetodosPago,
		"hoy":          date.Of(models.Ahora()),
		"detracciones": codigos,
		"retencion":    RetencionDe(emisor),
	})
}

func Store(r *web.Request) *web.Response {
	compra, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Compra #%d registrada", compra.ID))

	return web.Back()
}
