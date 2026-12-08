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
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
	"app/sunat"
)

// Una boleta por encima de este monto necesita identificar al comprador.
var maximoSinIdentificar = numeric.FromInt(700)

var NombresTipo = map[string]string{
	models.TipoFactura:   "factura",
	models.TipoBoleta:    "boleta",
	models.TipoNotaVenta: "nota de venta",
}

// ComprobanteForm es el comprobante que se pide al cobrar y para quién sale.
type ComprobanteForm struct {
	Tipo             string  `json:"tipo"`
	ClienteTipoDoc   string  `json:"cliente_tipo_doc"`
	ClienteNumDoc    string  `json:"cliente_num_doc"`
	ClienteNombre    string  `json:"cliente_nombre"`
	ClienteDireccion *string `json:"cliente_direccion"`
}

func (f *ComprobanteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tipo, reglas.Opcion(models.TipoNotaVenta, models.TipoBoleta, models.TipoFactura)).
			Label("comprobante"),
		rule.Field(&f.ClienteTipoDoc, reglas.Opcion(sunat.DocDNI, sunat.DocRUC, sunat.DocCE)).Label("tipo de documento"),
		rule.Field(&f.ClienteNumDoc, reglas.MaxTexto(15)).Label("número de documento"),
		rule.Field(&f.ClienteNombre, reglas.MaxTexto(200)).Label("nombre del cliente"),
		rule.Field(&f.ClienteDireccion, reglas.MaxTexto(200)).Label("dirección"),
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
}

func FacturacionDe(ctx context.Context, sucursalID int64) (Facturacion, error) {
	f := Facturacion{Tipos: []string{}}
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
func Calcular(items []models.PedidoItem, descuento, tasa numeric.Decimal) []models.ComprobanteLinea {
	var suma numeric.Decimal
	for _, i := range items {
		suma = suma.Add(i.Subtotal())
	}

	cien := numeric.FromInt(100)
	divisor := cien.Add(tasa)
	lineas := make([]models.ComprobanteLinea, 0, len(items))
	repartido := numeric.Decimal{}
	for k, i := range items {
		total := i.Subtotal()
		if descuento.Sign() > 0 && suma.Sign() > 0 {
			parte := descuento.Mul(total).Div(suma, 2)
			if k == len(items)-1 {
				parte = descuento.Sub(repartido)
			}
			repartido = repartido.Add(parte)
			total = total.Sub(parte)
		}
		total = total.Round(2)

		cantidad := numeric.FromInt(int64(i.Cantidad))
		valor := total.Mul(cien).Div(divisor, 2)
		codigo := fmt.Sprintf("P%d", i.ProductoID)
		lineas = append(lineas, models.ComprobanteLinea{
			Codigo:         &codigo,
			Descripcion:    i.Nombre,
			Unidad:         "NIU",
			Cantidad:       cantidad,
			Afectacion:     sunat.Gravado,
			PrecioUnitario: total.Div(cantidad, 10),
			ValorUnitario:  valor.Div(cantidad, 10),
			ValorVenta:     valor,
			IGV:            total.Sub(valor),
			Total:          total,
		})
	}

	return lineas
}

// Crear guarda el comprobante de un pedido recién cobrado: toma el siguiente número de su serie.
// Va dentro de la transacción del cobro.
func Crear(ctx context.Context, pedido models.Pedido, f ComprobanteForm, cliente sunat.Cliente, emisor *models.Emisor, userID int64) (models.Comprobante, *web.Response, error) {
	series, err := model.Query[models.Serie]().
		WhereEq("sucursal_id", pedido.SucursalID).WhereEq("tipo", f.Tipo).OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return models.Comprobante{}, nil, err
	}
	if len(series) == 0 {
		return models.Comprobante{}, web.Invalid("comprobante.tipo", fmt.Sprintf(
			"Esta sucursal no tiene serie de %s. Configúrala en Configuración › Facturación.", NombresTipo[f.Tipo])), nil
	}
	serie := series[0]
	if err := model.Update(ctx, &serie, db.Values{"ultimo": serie.Ultimo + 1}); err != nil {
		return models.Comprobante{}, nil, err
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
	for _, l := range lineas {
		c.OpGravadas = c.OpGravadas.Add(l.ValorVenta)
		c.IGV = c.IGV.Add(l.IGV)
		c.Total = c.Total.Add(l.Total)
	}
	if c.Electronico() && c.Total.Sign() <= 0 {
		return c, web.Invalid("descuento", "Una boleta o factura no puede salir en S/ 0."), nil
	}

	if err := model.Create(ctx, &c); err != nil {
		return c, nil, err
	}
	for i := range lineas {
		lineas[i].ComprobanteID = c.ID
		if err := model.Create(ctx, &lineas[i]); err != nil {
			return c, nil, err
		}
	}
	c.Lineas = lineas

	return c, nil, nil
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
	}
	if e.NombreComercial != nil {
		doc.Empresa.NombreComercial = *e.NombreComercial
	}
	if c.ClienteDireccion != nil {
		doc.Cliente.Direccion = *c.ClienteDireccion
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

	c, err := model.Query[models.Comprobante]().WhereEq("id", id).With("lineas").First(ctx)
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
func DeSucursal(ctx context.Context, sucursalID int64) ([]models.Comprobante, error) {
	return model.Query[models.Comprobante]().
		WhereEq("sucursal_id", sucursalID).OrderByDesc("id").Limit(500).Get(ctx)
}

// Index lleva a los comprobantes de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "comprobantes.show")
}

func Show(r *web.Request) *web.Response {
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
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			lista, err = DeSucursal(ctx, sucursal.ID)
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
	})
}
