// Package libros exporta para el contador los libros electrónicos del mes: el Registro de Ventas e
// Ingresos y el Registro de Compras, en el TXT del PLE de SUNAT o en CSV para Excel.
package libros

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/handlers/porpagar"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/ple"
	"app/reglas"
)

const (
	Ventas  = "ventas"
	Compras = "compras"
)

type Filtro struct {
	// AAAA-MM; vacío es el mes pasado.
	Periodo string `json:"periodo"`
	Formato string `json:"formato"`
	// Ids separados por comas; vacío son todas las sucursales del usuario.
	Sucursales string `json:"sucursales"`
}

func (f *Filtro) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Periodo, reglas.Formato(`^\d{4}-(0[1-9]|1[0-2])$`, "Elige el mes como 2026-12.")).Label("periodo"),
		rule.Field(&f.Formato, reglas.Opcion("txt", "csv")).Label("formato"),
		rule.Field(&f.Sucursales, reglas.Formato(`^\d+(,\d+)*$`, "Elige las sucursales.")).Label("sucursales"),
	)
}

// PeriodoDe lee "2026-12"; vacío es el mes anterior al de hoy.
func PeriodoDe(texto string) ple.Periodo {
	if anio, mes, ok := strings.Cut(texto, "-"); ok {
		a, _ := strconv.Atoi(anio)
		m, _ := strconv.Atoi(mes)
		return ple.Periodo{Anio: a, Mes: m}
	}
	pasado := date.Of(models.Ahora()).AddMonths(-1)

	return ple.Periodo{Anio: pasado.Year, Mes: int(pasado.Month)}
}

// Elegidas son las sucursales pedidas que el usuario puede ver; sin pedir, todas las suyas.
func Elegidas(r *web.Request, pedidas string) ([]models.Sucursal, []int64, error) {
	disponibles, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return nil, nil, err
	}
	var ids []int64
	for _, s := range disponibles {
		if pedidas == "" || slices.Contains(strings.Split(pedidas, ","), strconv.FormatInt(s.ID, 10)) {
			ids = append(ids, s.ID)
		}
	}

	return disponibles, ids, nil
}

// Descarga es el archivo generado.
type Descarga struct {
	Nombre    string
	Contenido []byte
}

// Generar arma el libro de la ruta (ventas o compras) del periodo y las sucursales pedidas; lo comparten
// la web y la API.
func Generar(r *web.Request) (Descarga, *web.Response) {
	if err := auth.Authorize(r, models.Can("ple.export")); err != nil {
		return Descarga{}, web.Fail(err)
	}

	libro := r.PathValue("libro")
	if libro != Ventas && libro != Compras {
		return Descarga{}, web.Abort(http.StatusNotFound)
	}
	filtro, err := r.Query[Filtro]()
	if err != nil {
		return Descarga{}, web.Fail(err)
	}

	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return Descarga{}, web.Fail(err)
	}
	if emisor == nil {
		return Descarga{}, web.Invalid("periodo", "Configura los datos de la empresa en Configuración › Facturación.")
	}
	_, sucursales, err := Elegidas(r, filtro.Sucursales)
	if err != nil {
		return Descarga{}, web.Fail(err)
	}

	periodo := PeriodoDe(filtro.Periodo)
	var registro ple.Libro
	if libro == Ventas {
		registro, err = RegistroVentas(r, periodo, sucursales)
	} else {
		registro, err = RegistroCompras(r, periodo, sucursales)
	}
	if err != nil {
		return Descarga{}, web.Fail(err)
	}

	if filtro.Formato == "csv" {
		nombre := fmt.Sprintf("registro-%s-%04d-%02d.csv", libro, periodo.Anio, periodo.Mes)
		return Descarga{Nombre: nombre, Contenido: registro.CSV()}, nil
	}

	return Descarga{Nombre: registro.Archivo(emisor.RUC, periodo), Contenido: registro.TXT()}, nil
}

// limites son el primer instante del mes y el del siguiente, en hora de Lima.
func limites(p ple.Periodo) (time.Time, time.Time) {
	desde := time.Date(p.Anio, time.Month(p.Mes), 1, 0, 0, 0, 0, models.Lima)

	return desde, desde.AddDate(0, 1, 0)
}

var tiposVenta = []any{models.TipoFactura, models.TipoBoleta, models.TipoNotaCredito, models.TipoNotaDebito}

// RegistroVentas anota las facturas, boletas y notas emitidas en el mes (no las notas de venta, que son
// internas). Las rechazadas por SUNAT van como anuladas.
func RegistroVentas(ctx context.Context, p ple.Periodo, sucursales []int64) (ple.Libro, error) {
	desde, hasta := limites(p)
	filtro, args := porpagar.EnSucursales("sucursal_id", sucursales)
	emitidos, err := model.Query[models.Comprobante]().
		WhereRaw(filtro, args...).WhereIn("tipo", tiposVenta).
		WhereGe("emitido_en", desde).WhereLt("emitido_en", hasta).
		With("afectado").OrderBy("emitido_en").OrderBy("id").Get(ctx)
	if err != nil {
		return ple.Libro{}, err
	}

	ventas := make([]ple.Venta, len(emitidos))
	for i, c := range emitidos {
		ventas[i] = venta(c)
	}

	return ple.RegistroVentas(p, ventas), nil
}

func venta(c models.Comprobante) ple.Venta {
	v := ple.Venta{
		CUO: strconv.FormatInt(c.ID, 10), Emision: date.Of(c.EmitidoEn.In(models.Lima)), Tipo: c.Tipo, Serie: c.Serie,
		Numero: c.Numero, ClienteTipoDoc: c.ClienteTipoDoc, ClienteNumDoc: c.ClienteNumDoc, ClienteNombre: c.ClienteNombre,
		BaseGravada: c.OpGravadas, IGV: c.IGV, Exonerada: c.OpExoneradas, Inafecta: c.OpInafectas, Total: c.Total,
		Moneda: c.Moneda, Estado: ple.VentaDelPeriodo,
	}
	// Una boleta a "clientes varios" no identifica al comprador: el PLE la admite sin documento.
	if c.ClienteNumDoc == "00000000" {
		v.ClienteTipoDoc, v.ClienteNumDoc = "", ""
	}
	if c.Estado == models.ComprobanteRechazado {
		v.Estado = ple.VentaAnulada
	}
	if c.Tipo == models.TipoNotaCredito {
		v.BaseGravada, v.IGV, v.Exonerada, v.Inafecta, v.Total = v.BaseGravada.Neg(), v.IGV.Neg(), v.Exonerada.Neg(),
			v.Inafecta.Neg(), v.Total.Neg()
	}
	if a := c.Afectado; a != nil {
		v.Referencia = &ple.Referencia{
			Emision: date.Of(a.EmitidoEn.In(models.Lima)), Tipo: a.Tipo, Serie: a.Serie, Numero: strconv.Itoa(a.Numero),
		}
	}

	return v
}

// tiposCompra son los comprobantes de compra que van al registro, con su código de la tabla 10. Las
// guías y lo que no tiene comprobante no se anotan.
var tiposCompra = map[string]string{"factura": "01", "boleta": "03", "ticket": "12"}

var docsProveedor = map[string]string{"ruc": "6", "dni": "1", "otro": "0"}

// tasaGeneral es el IGV (16 % más 2 % de IPM) con que se desglosa una factura de compra registrada sin
// su IGV; los proveedores facturan con la tasa general aunque el restaurante venda con una reducida.
var tasaGeneral = numeric.FromInt(18)

// RegistroCompras anota las compras registradas del mes con factura, boleta o ticket.
func RegistroCompras(ctx context.Context, p ple.Periodo, sucursales []int64) (ple.Libro, error) {
	filtro, args := porpagar.EnSucursales("sucursal_id", sucursales)
	tipos := []any{"factura", "boleta", "ticket"}
	registradas, err := model.Query[models.Compra]().
		WhereRaw(filtro, args...).WhereEq("estado", models.CompraRegistrada).WhereIn("tipo_doc", tipos).
		WhereGe("fecha", p.Desde()).WhereLe("fecha", p.Hasta()).
		With("proveedor").OrderBy("fecha").OrderBy("id").Get(ctx)
	if err != nil {
		return ple.Libro{}, err
	}

	lista := make([]ple.Compra, len(registradas))
	for i, c := range registradas {
		lista[i] = compra(c)
	}

	return ple.RegistroCompras(p, lista), nil
}

func compra(c models.Compra) ple.Compra {
	pc := ple.Compra{
		CUO: strconv.FormatInt(c.ID, 10), Emision: c.Fecha, Tipo: tiposCompra[c.TipoDoc], Total: c.Total, Moneda: "PEN",
		Retencion: c.RetencionMonto.Sign() > 0, Estado: ple.CompraSinCredito,
	}
	if c.Numero != nil {
		pc.Serie, pc.Numero = ple.SerieNumero(*c.Numero)
	}
	if pr := c.Proveedor; pr != nil {
		pc.ProveedorTipoDoc, pc.ProveedorNombre = docsProveedor[pr.TipoDoc], pr.RazonSocial
		if pr.NumDoc != nil {
			pc.ProveedorNumDoc = *pr.NumDoc
		}
	}
	if c.DetraccionConstancia != nil {
		pc.DetraccionFecha, pc.DetraccionConstancia = c.DetraccionFecha, *c.DetraccionConstancia
	}

	if c.TipoDoc != "factura" {
		pc.NoGravada = c.Total
		return pc
	}
	igv := IGVIncluido(c.Total, tasaGeneral)
	if c.IGV != nil {
		igv = *c.IGV
	}
	pc.BaseGravada, pc.IGV, pc.Estado = c.Total.Sub(igv), igv, ple.CompraConCredito

	return pc
}

// IGVIncluido es el impuesto contenido en un total que ya lo incluye.
func IGVIncluido(total, tasa numeric.Decimal) numeric.Decimal {
	cien := numeric.FromInt(100)
	base := total.Mul(cien).Div(cien.Add(tasa), 2)

	return total.Sub(base)
}

// Resumen cuenta lo que irá en cada libro del periodo, para la pantalla.
type Resumen struct {
	Ventas         int             `json:"ventas"`
	TotalVentas    numeric.Decimal `json:"total_ventas"`
	Anuladas       int             `json:"anuladas"`
	Compras        int             `json:"compras"`
	TotalCompras   numeric.Decimal `json:"total_compras"`
	Detracciones   int             `json:"detracciones"`
	ConRetenciones int             `json:"con_retenciones"`
}

func resumir(ventas, compras ple.Libro) Resumen {
	var r Resumen
	r.Ventas, r.Compras = len(ventas.Filas), len(compras.Filas)
	for _, f := range ventas.Filas {
		r.TotalVentas = r.TotalVentas.Add(numeric.MustParse(f[24]))
		if f[34] == ple.VentaAnulada {
			r.Anuladas++
		}
	}
	for _, f := range compras.Filas {
		r.TotalCompras = r.TotalCompras.Add(numeric.MustParse(f[23]))
		if f[32] != "" {
			r.Detracciones++
		}
		if f[33] != "" {
			r.ConRetenciones++
		}
	}

	return r
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("ple.export")); err != nil {
		return web.Fail(err)
	}

	var filtro Filtro
	if err := r.QueryInto(&filtro); err != nil {
		return web.Fail(err)
	}
	periodo := PeriodoDe(filtro.Periodo)
	sucursales, ids, err := Elegidas(r, filtro.Sucursales)
	if err != nil {
		return web.Fail(err)
	}
	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return web.Fail(err)
	}
	ventas, err := RegistroVentas(r, periodo, ids)
	if err != nil {
		return web.Fail(err)
	}
	compras, err := RegistroCompras(r, periodo, ids)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Libros/Index", inertia.Props{
		"periodo":    fmt.Sprintf("%04d-%02d", periodo.Anio, periodo.Mes),
		"sucursales": sucursales,
		"elegidas":   ids,
		"emisor":     emisor,
		"resumen":    resumir(ventas, compras),
		"archivos": map[string]string{
			Ventas:  ventas.Archivo(rucDe(emisor), periodo),
			Compras: compras.Archivo(rucDe(emisor), periodo),
		},
	})
}

func rucDe(emisor *models.Emisor) string {
	if emisor == nil {
		return "00000000000"
	}

	return emisor.RUC
}

func Show(r *web.Request) *web.Response {
	descarga, fail := Generar(r)
	if fail != nil {
		return fail
	}

	return web.Attachment(descarga.Nombre, bytes.NewReader(descarga.Contenido))
}
