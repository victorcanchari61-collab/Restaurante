// Package comprobantes emite la nota de venta, boleta o factura de una cuenta cobrada, la envía a SUNAT
// y lista lo emitido.
package comprobantes

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/detracciones"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
	"app/sunat"
)

// Una boleta por encima de este monto necesita identificar al comprador.
var maximoSinIdentificar = numeric.FromInt(700)

var NombresTipo = map[string]string{
	models.TipoFactura:     "factura",
	models.TipoBoleta:      "boleta",
	models.TipoNotaVenta:   "nota de venta",
	models.TipoNotaCredito: "nota de crédito",
	models.TipoNotaDebito:  "nota de débito",
	models.TipoGuia:        "guía de remisión",
}

// ComprobanteForm es el comprobante que se pide al cobrar y para quién sale.
type ComprobanteForm struct {
	Tipo             string  `json:"tipo"`
	ClienteTipoDoc   string  `json:"cliente_tipo_doc"`
	ClienteNumDoc    string  `json:"cliente_num_doc"`
	ClienteNombre    string  `json:"cliente_nombre"`
	ClienteDireccion *string `json:"cliente_direccion"`
	// Solo facturas de servicios sujetos a detracción (catering, eventos): el código del catálogo.
	DetraccionCodigo *string `json:"detraccion_codigo"`
}

func (f *ComprobanteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tipo, reglas.Opcion(models.TipoNotaVenta, models.TipoBoleta, models.TipoFactura)).
			Label("comprobante"),
		rule.Field(&f.ClienteTipoDoc, reglas.Opcion(sunat.DocDNI, sunat.DocRUC, sunat.DocCE)).Label("tipo de documento"),
		rule.Field(&f.ClienteNumDoc, reglas.MaxTexto(15)).Label("número de documento"),
		rule.Field(&f.ClienteNombre, reglas.MaxTexto(200)).Label("nombre del cliente"),
		rule.Field(&f.ClienteDireccion, reglas.MaxTexto(200)).Label("dirección"),
		rule.Field(&f.DetraccionCodigo, reglas.Formato(`^\d{3}$`, "Elige un código de detracción.")).Label("detracción"),
	)
}

var (
	soloDNI = regexp.MustCompile(`^\d{8}$`)
	soloRUC = regexp.MustCompile(`^(10|15|16|17|20)\d{9}$`)
	soloCE  = regexp.MustCompile(`^[A-Za-z0-9]{6,12}$`)
)

// Cliente revisa los datos del comprador según el comprobante. Sin documento, una boleta o nota de venta
// sale a "CLIENTES VARIOS"; la factura siempre necesita RUC.
func Cliente(f ComprobanteForm, total numeric.Decimal) (sunat.Cliente, *web.Response) {
	num := strings.TrimSpace(f.ClienteNumDoc)
	nombre := strings.ToUpper(strings.TrimSpace(f.ClienteNombre))
	direccion := ""
	if f.ClienteDireccion != nil {
		direccion = strings.TrimSpace(*f.ClienteDireccion)
	}

	if f.Tipo == models.TipoFactura {
		if !soloRUC.MatchString(num) {
			return sunat.Cliente{}, web.Invalid("comprobante.cliente_num_doc", "La factura necesita el RUC del cliente (11 dígitos).")
		}
		if nombre == "" {
			return sunat.Cliente{}, web.Invalid("comprobante.cliente_nombre", "Escribe la razón social del cliente.")
		}
		return sunat.Cliente{TipoDoc: sunat.DocRUC, NumDoc: num, Nombre: nombre, Direccion: direccion}, nil
	}

	if num == "" {
		if f.Tipo == models.TipoBoleta && total.Cmp(maximoSinIdentificar) > 0 {
			return sunat.Cliente{}, web.Invalid("comprobante.cliente_num_doc", "Una boleta de más de S/ 700 necesita el documento del cliente.")
		}
		if nombre == "" {
			nombre = "CLIENTES VARIOS"
		}
		return sunat.Cliente{TipoDoc: sunat.DocDNI, NumDoc: "00000000", Nombre: nombre, Direccion: direccion}, nil
	}

	tipo := f.ClienteTipoDoc
	if tipo == "" {
		tipo = sunat.DocDNI
		if len(num) == 11 {
			tipo = sunat.DocRUC
		}
	}
	valido := map[string]*regexp.Regexp{sunat.DocDNI: soloDNI, sunat.DocRUC: soloRUC, sunat.DocCE: soloCE}[tipo]
	if !valido.MatchString(num) || num == "00000000" {
		return sunat.Cliente{}, web.Invalid("comprobante.cliente_num_doc", "El número de documento no es válido.")
	}
	if nombre == "" {
		return sunat.Cliente{}, web.Invalid("comprobante.cliente_nombre", "Escribe el nombre del cliente.")
	}

	return sunat.Cliente{TipoDoc: tipo, NumDoc: num, Nombre: nombre, Direccion: direccion}, nil
}

// EmisorActual es la empresa configurada para facturar; nil si aún no se configura.
func EmisorActual(ctx context.Context) (*models.Emisor, error) {
	emisores, err := model.Query[models.Emisor]().OrderBy("id").Limit(1).Get(ctx)
	if err != nil || len(emisores) == 0 {
		return nil, err
	}

	return &emisores[0], nil
}

// Puede revisa, antes de cobrar, que el comprobante pedido se pueda emitir.
func Puede(ctx context.Context, tipo string) (*models.Emisor, *web.Response, error) {
	emisor, err := EmisorActual(ctx)
	if err != nil {
		return nil, nil, err
	}
	if tipo != models.TipoNotaVenta && (emisor == nil || !emisor.Listo()) {
		return nil, web.Invalid("comprobante.tipo",
			"Para emitir boletas y facturas configura la facturación electrónica (Configuración › Facturación)."), nil
	}

	return emisor, nil, nil
}

// Facturacion dice qué comprobantes puede emitir la caja de una sucursal.
type Facturacion struct {
	Tipos   []string `json:"tipos"`
	Entorno string   `json:"entorno"`
	// Los códigos para una factura con detracción; vacío si no hay cuenta del Banco de la Nación.
	Detracciones []models.DetraccionCodigo `json:"detracciones"`
}

func FacturacionDe(ctx context.Context, sucursalID int64) (Facturacion, error) {
	f := Facturacion{Tipos: []string{}, Detracciones: []models.DetraccionCodigo{}}
	emisor, err := EmisorActual(ctx)
	if err != nil {
		return f, err
	}
	series, err := model.Query[models.Serie]().WhereEq("sucursal_id", sucursalID).OrderBy("id").Get(ctx)
	if err != nil {
		return f, err
	}

	electronico := emisor != nil && emisor.Listo()
	if electronico {
		f.Entorno = emisor.Entorno
	}
	if electronico && emisor.CuentaDetracciones != nil {
		if f.Detracciones, err = detracciones.Activos(ctx); err != nil {
			return f, err
		}
	}
	for _, tipo := range []string{models.TipoNotaVenta, models.TipoBoleta, models.TipoFactura} {
		if tipo != models.TipoNotaVenta && !electronico {
			continue
		}
		for _, serie := range series {
			if serie.Tipo == tipo {
				f.Tipos = append(f.Tipos, tipo)
				break
			}
		}
	}

	return f, nil
}

// Calcular reparte el descuento entre los platos y saca el valor sin IGV y el impuesto de cada uno.
// Los precios de la carta ya incluyen el IGV: el total del comprobante es exactamente lo que se cobra.
// Lo que rebaja una promoción (happy hour) va en la línea de su plato; el resto del descuento se
// reparte en proporción a lo que queda de cada uno.
func Calcular(items []models.PedidoItem, descuento, tasa numeric.Decimal) []models.ComprobanteLinea {
	netos := make([]numeric.Decimal, len(items))
	var promocion, suma numeric.Decimal
	for k, i := range items {
		promocion = promocion.Add(i.PromocionDescuento)
		netos[k] = i.Subtotal().Sub(i.PromocionDescuento)
	}
	resto := descuento.Sub(promocion)
	if resto.Sign() < 0 {
		// El descuento no incluye las rebajas guardadas (cobro anterior a ellas): se reparte todo.
		resto = descuento
		for k, i := range items {
			netos[k] = i.Subtotal()
		}
	}
	for _, n := range netos {
		suma = suma.Add(n)
	}

	lineas := make([]models.ComprobanteLinea, 0, len(items))
	repartido := numeric.Decimal{}
	for k, i := range items {
		total := netos[k]
		if resto.Sign() > 0 && suma.Sign() > 0 {
			parte := resto.Mul(total).Div(suma, 2)
			if k == len(items)-1 {
				parte = resto.Sub(repartido)
			}
			repartido = repartido.Add(parte)
			total = total.Sub(parte)
		}
		l := Linea(descripcion(i), "NIU", numeric.FromInt(int64(i.Cantidad)), total, tasa)
		codigo := fmt.Sprintf("P%d", i.ProductoID)
		l.Codigo = &codigo
		lineas = append(lineas, l)
	}

	return lineas
}

// descripcion es el plato con lo elegido ("Lomo saltado (3/4, +Queso)"), recortado a lo que cabe en la línea.
func descripcion(i models.PedidoItem) string {
	texto := []rune(i.Descripcion())
	if len(texto) > 500 {
		return string(texto[:499]) + "…"
	}

	return string(texto)
}

// Linea arma una línea gravada desde su total con IGV: el valor sin IGV, el impuesto y los precios unitarios.
func Linea(descripcion, unidad string, cantidad, total, tasa numeric.Decimal) models.ComprobanteLinea {
	total = total.Round(2)
	cien := numeric.FromInt(100)
	valor := total.Mul(cien).Div(cien.Add(tasa), 2)

	return models.ComprobanteLinea{
		Descripcion:    descripcion,
		Unidad:         unidad,
		Cantidad:       cantidad,
		Afectacion:     sunat.Gravado,
		PrecioUnitario: total.Div(cantidad, 10),
		ValorUnitario:  valor.Div(cantidad, 10),
		ValorVenta:     valor,
		IGV:            total.Sub(valor),
		Total:          total,
	}
}

// Numerar toma el siguiente número de la serie de ese tipo en la sucursal; con prefijo, solo de las series
// que empiezan así (las notas sobre facturas van en series F…, las de boletas en B…). Va dentro de una transacción.
func Numerar(ctx context.Context, sucursalID int64, tipo, prefijo, campo string) (models.Serie, *web.Response, error) {
	series, err := model.Query[models.Serie]().
		WhereEq("sucursal_id", sucursalID).WhereEq("tipo", tipo).OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return models.Serie{}, nil, err
	}
	for _, serie := range series {
		if strings.HasPrefix(serie.Serie, prefijo) {
			return serie, nil, model.Update(ctx, &serie, db.Values{"ultimo": serie.Ultimo + 1})
		}
	}

	falta := NombresTipo[tipo]
	if prefijo != "" {
		falta += " (serie " + prefijo + "…)"
	}
	return models.Serie{}, web.Invalid(campo, "Esta sucursal no tiene serie de "+falta+". Configúrala en Configuración › Facturación."), nil
}

// Guardar suma los importes de las líneas en el comprobante y lo guarda con ellas.
func Guardar(ctx context.Context, c *models.Comprobante, lineas []models.ComprobanteLinea) error {
	for _, l := range lineas {
		c.OpGravadas = c.OpGravadas.Add(l.ValorVenta)
		c.IGV = c.IGV.Add(l.IGV)
		c.Total = c.Total.Add(l.Total)
	}
	if err := model.Create(ctx, c); err != nil {
		return err
	}
	for i := range lineas {
		lineas[i].ID = 0
		lineas[i].ComprobanteID = c.ID
		if err := model.Create(ctx, &lineas[i]); err != nil {
			return err
		}
	}
	c.Lineas = lineas

	return nil
}

// Crear guarda el comprobante de un pedido recién cobrado: toma el siguiente número de su serie.
// Va dentro de la transacción del cobro.
func Crear(ctx context.Context, pedido models.Pedido, f ComprobanteForm, cliente sunat.Cliente, emisor *models.Emisor, userID int64) (models.Comprobante, *web.Response, error) {
	// Las series de nota de venta, boleta y factura se toman tal cual; F… y B… solo distinguen a las notas.
	serie, fail, err := Numerar(ctx, pedido.SucursalID, f.Tipo, "", "comprobante.tipo")
	if err != nil || fail != nil {
		return models.Comprobante{}, fail, err
	}

	items, err := model.Query[models.PedidoItem]().
		WhereEq("pedido_id", pedido.ID).WhereNe("estado", models.ItemAnulado).OrderBy("id").Get(ctx)
	if err != nil {
		return models.Comprobante{}, nil, err
	}

	tasa, entorno, estado := numeric.FromInt(18), models.EntornoInterno, models.ComprobanteEmitido
	if emisor != nil {
		tasa = emisor.TasaIGV
	}
	if f.Tipo != models.TipoNotaVenta {
		entorno, estado = emisor.Entorno, models.ComprobantePendiente
	}

	lineas := Calcular(items, pedido.Descuento, tasa)
	if pedido.Envio.Sign() > 0 {
		envio := Linea("Servicio de delivery", "ZZ", numeric.FromInt(1), pedido.Envio, tasa)
		codigo := "DELIVERY"
		envio.Codigo = &codigo
		lineas = append(lineas, envio)
	}
	c := models.Comprobante{
		PedidoID:       &pedido.ID,
		SucursalID:     pedido.SucursalID,
		UserID:         userID,
		Tipo:           f.Tipo,
		Serie:          serie.Serie,
		Numero:         serie.Ultimo,
		Entorno:        entorno,
		EmitidoEn:      time.Now(),
		Moneda:         "PEN",
		ClienteTipoDoc: cliente.TipoDoc,
		ClienteNumDoc:  cliente.NumDoc,
		ClienteNombre:  cliente.Nombre,
		Estado:         estado,
	}
	if cliente.Direccion != "" {
		c.ClienteDireccion = &cliente.Direccion
	}
	if c.Electronico() && pedido.Total.Sub(pedido.Descuento).Add(pedido.Envio).Sign() <= 0 {
		return c, web.Invalid("descuento", "Una boleta o factura no puede salir en S/ 0."), nil
	}
	if f.DetraccionCodigo != nil && *f.DetraccionCodigo != "" {
		if fail, err := Detraer(ctx, &c, *f.DetraccionCodigo, lineas, emisor); err != nil || fail != nil {
			return c, fail, err
		}
	}

	return c, nil, Guardar(ctx, &c, lineas)
}

// Documento arma, desde lo guardado, el comprobante que se firma.
func Documento(c models.Comprobante, e models.Emisor) sunat.Comprobante {
	doc := sunat.Comprobante{
		Tipo: c.Tipo, Serie: c.Serie, Numero: c.Numero, Emision: c.EmitidoEn, Moneda: c.Moneda, TasaIGV: e.TasaIGV,
		Empresa: sunat.Empresa{
			RUC: e.RUC, RazonSocial: e.RazonSocial, Direccion: e.Direccion, Ubigeo: e.Ubigeo,
			Departamento: e.Departamento, Provincia: e.Provincia, Distrito: e.Distrito,
		},
		Cliente:      sunat.Cliente{TipoDoc: c.ClienteTipoDoc, NumDoc: c.ClienteNumDoc, Nombre: c.ClienteNombre},
		OpGravadas:   c.OpGravadas,
		OpExoneradas: c.OpExoneradas,
		OpInafectas:  c.OpInafectas,
		IGV:          c.IGV,
		Total:        c.Total,
		Detraccion:   detraccionDe(c),
	}
	if e.NombreComercial != nil {
		doc.Empresa.NombreComercial = *e.NombreComercial
	}
	if c.ClienteDireccion != nil {
		doc.Cliente.Direccion = *c.ClienteDireccion
	}
	if a := c.Afectado; a != nil && c.MotivoCodigo != nil {
		doc.Referencia = &sunat.Referencia{Tipo: a.Tipo, Documento: a.Documento(), Motivo: *c.MotivoCodigo}
		if c.MotivoDescripcion != nil {
			doc.Referencia.Descripcion = *c.MotivoDescripcion
		}
	}
	for _, l := range c.Lineas {
		linea := sunat.Linea{
			Descripcion: l.Descripcion, Unidad: l.Unidad, Cantidad: l.Cantidad, Afectacion: l.Afectacion,
			PrecioUnitario: l.PrecioUnitario, ValorUnitario: l.ValorUnitario, ValorVenta: l.ValorVenta, IGV: l.IGV, Total: l.Total,
		}
		if l.Codigo != nil {
			linea.Codigo = *l.Codigo
		}
		doc.Lineas = append(doc.Lineas, linea)
	}

	return doc
}

// reintentables son los estados desde los que se puede (volver a) enviar.
var reintentables = []any{models.ComprobantePendiente, models.ComprobanteError}

// Enviar firma el comprobante la primera vez y lo manda a SUNAT. Un reenvío usa el mismo XML firmado.
// Si otro proceso ya lo está enviando, devuelve el comprobante tal cual.
func Enviar(ctx context.Context, id int64) (models.Comprobante, error) {
	tomado, err := model.Query[models.Comprobante]().
		WhereEq("id", id).WhereIn("estado", reintentables).
		Update(ctx, db.Values{"estado": models.ComprobanteEnviando, "updated_at": time.Now()})
	if err == nil && tomado == 0 {
		// Un envío que quedó colgado (se cayó el servidor a medias) se puede retomar a los dos minutos.
		tomado, err = model.Query[models.Comprobante]().
			WhereEq("id", id).WhereEq("estado", models.ComprobanteEnviando).WhereLt("updated_at", time.Now().Add(-2*time.Minute)).
			Update(ctx, db.Values{"estado": models.ComprobanteEnviando, "updated_at": time.Now()})
	}
	if err != nil {
		return models.Comprobante{}, err
	}

	c, err := model.Query[models.Comprobante]().WhereEq("id", id).With("lineas", "afectado").First(ctx)
	if err != nil || tomado == 0 {
		return c, err
	}

	fallo := func(mensaje string) (models.Comprobante, error) {
		return c, model.Update(ctx, &c, db.Values{"estado": models.ComprobanteError, "sunat_mensaje": mensaje})
	}

	emisor, err := EmisorActual(ctx)
	if err != nil {
		return c, err
	}
	if emisor == nil || !emisor.Listo() {
		return fallo("Falta configurar la facturación electrónica (clave SOL y certificado).")
	}

	if c.XML == nil {
		cert, err := sunat.LeerCertificado([]byte(emisor.Certificado.Value), "")
		if err != nil {
			return fallo(err.Error())
		}
		firmado, hash, err := sunat.Firmar(Documento(c, *emisor).XML(), cert)
		if err != nil {
			return fallo("No se pudo firmar: " + err.Error())
		}
		if err := model.Update(ctx, &c, db.Values{"xml": string(firmado), "hash": hash}); err != nil {
			return c, err
		}
	}

	cred := sunat.Credenciales{RUC: emisor.RUC, Usuario: *emisor.UsuarioSOL, Clave: emisor.ClaveSOL.Value}
	r := sunat.Enviar(ctx, c.Entorno, cred, Documento(c, *emisor).Nombre(), []byte(*c.XML))

	valores := db.Values{
		"estado":        r.Estado,
		"sunat_codigo":  nil,
		"sunat_mensaje": r.Mensaje,
		"sunat_notas":   nil,
		"enviado_en":    time.Now(),
	}
	if r.Codigo != "" {
		valores["sunat_codigo"] = r.Codigo
	}
	if len(r.Notas) > 0 {
		notas, _ := json.Marshal(r.Notas)
		valores["sunat_notas"] = string(notas)
	}
	if len(r.CDR) > 0 {
		valores["cdr"] = base64.StdEncoding.EncodeToString(r.CDR)
	}

	return c, model.Update(ctx, &c, valores)
}

// Resultado resume en una línea cómo quedó el comprobante.
func Resultado(c models.Comprobante) string {
	doc := c.Documento()
	switch c.Estado {
	case models.ComprobanteEmitido:
		return doc + " emitida"
	case models.ComprobanteAceptado:
		return doc + " aceptada por SUNAT"
	case models.ComprobanteObservado:
		return doc + " aceptada con observaciones"
	case models.ComprobanteRechazado:
		return doc + " rechazada por SUNAT"
	default:
		return doc + " pendiente de envío a SUNAT"
	}
}

// ComprobanteDelUsuario carga el comprobante de la ruta; para un usuario de otra sucursal responde 404.
func ComprobanteDelUsuario(r *web.Request) (models.Comprobante, *web.Response) {
	c, err := model.FromRoute[models.Comprobante](r, "comprobante")
	if err != nil {
		return c, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(c.SucursalID) {
		return c, web.Abort(http.StatusNotFound)
	}

	return c, nil
}

// DeSucursal lista los últimos comprobantes de la sucursal, del más reciente al más antiguo.
var tiposDeNota = []string{models.TipoNotaCredito, models.TipoNotaDebito}

// DeSucursal lista las boletas, facturas y notas de venta, cada una con las notas que la corrigen.
func DeSucursal(ctx context.Context, sucursalID int64) ([]models.Comprobante, error) {
	return model.Query[models.Comprobante]().
		WhereEq("sucursal_id", sucursalID).WhereNotIn("tipo", tiposDeNota).
		With("lineas", "notas").OrderByDesc("id").Limit(500).Get(ctx)
}

// NotasDeSucursal lista las notas de crédito y débito, cada una con el comprobante que modifica.
func NotasDeSucursal(ctx context.Context, sucursalID int64) ([]models.Comprobante, error) {
	return model.Query[models.Comprobante]().
		WhereEq("sucursal_id", sucursalID).WhereIn("tipo", tiposDeNota).
		With("lineas", "afectado").OrderByDesc("id").Limit(500).Get(ctx)
}

// Index lleva a los comprobantes de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "comprobantes.show")
}

func Show(r *web.Request) *web.Response {
	return Vista(r, "ventas", DeSucursal)
}

// Vista arma la página de comprobantes de la sucursal: "ventas" (boletas y facturas) o "notas".
func Vista(r *web.Request, vista string, listar func(context.Context, int64) ([]models.Comprobante, error)) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		lista      []models.Comprobante
		sucursales []models.Sucursal
		emisor     *models.Emisor
		cuentas    []models.Cuenta
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			lista, err = listar(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			emisor, err = EmisorActual(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			// Para devolver (o cobrar) una nota por una cuenta.
			cuentas, err = model.Query[models.Cuenta]().WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	entorno := ""
	if emisor != nil {
		entorno = emisor.Entorno
	}

	return inertia.Render("Comprobantes/Index", inertia.Props{
		"sucursal":     sucursal,
		"sucursales":   sucursales,
		"comprobantes": lista,
		"entorno":      entorno,
		"vista":        vista,
		"cuentas":      cuentas,
	})
}
