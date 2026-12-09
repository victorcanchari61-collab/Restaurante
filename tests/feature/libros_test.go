package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func emitido(t *testing.T, client *laraveltest.Client, c models.Comprobante) models.Comprobante {
	t.Helper()
	c.Entorno, c.Moneda = "beta", "PEN"
	if c.ClienteTipoDoc == "" {
		c.ClienteTipoDoc, c.ClienteNumDoc, c.ClienteNombre = "6", "20100066603", "CLIENTE SAC"
	}
	c.OpGravadas = c.Total.Mul(numeric.FromInt(100)).Div(numeric.FromInt(118), 2)
	c.IGV = c.Total.Sub(c.OpGravadas)
	if err := model.Create(client.Context(), &c); err != nil {
		t.Fatal(err)
	}

	return c
}

func lineasDe(t *testing.T, cuerpo string, campos int) [][]string {
	t.Helper()
	var filas [][]string
	for _, linea := range strings.Split(strings.TrimSuffix(cuerpo, "\r\n"), "\r\n") {
		f := strings.Split(strings.TrimSuffix(linea, "|"), "|")
		if len(f) != campos {
			t.Fatalf("la línea tiene %d campos y debe tener %d: %s", len(f), campos, linea)
		}
		filas = append(filas, f)
	}

	return filas
}

func TestLibrosElectronicosParaElContador(t *testing.T) {
	client := tests.New(t)
	contador := userWithRole(t, client, models.RoleAdmin, "ple.export", "facturacion.config")
	cajero := userWithRole(t, client, models.RoleCajero, "comprobante.list")
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	api := client.ActingAs(&contador)
	ctx := client.Context()

	client.ActingAs(&cajero).Get("/api/libros/ventas?periodo=2026-11").AssertForbidden()
	client.ActingAs(&cajero).Get("/libros").AssertForbidden()
	api.GetJSON("/api/libros/ventas?periodo=2026-11").
		AssertInvalidMessage("periodo", "Configura los datos de la empresa en Configuración › Facturación.")
	configurarEmpresa(t, api)

	noviembre := func(dia, hora int) time.Time { return time.Date(2026, 11, dia, hora, 0, 0, 0, models.Lima) }
	base := models.Comprobante{SucursalID: sucursal.ID, UserID: contador.ID, Estado: models.ComprobanteAceptado}
	nueva := func(tipo, serie string, numero int, emision time.Time, total string) models.Comprobante {
		c := base
		c.Tipo, c.Serie, c.Numero, c.EmitidoEn, c.Total = tipo, serie, numero, emision, numeric.MustParse(total)
		return c
	}
	factura := emitido(t, client, nueva(models.TipoFactura, "F001", 41, noviembre(3, 12), "1180"))
	varios := nueva(models.TipoBoleta, "B001", 7, noviembre(4, 9), "50")
	varios.ClienteTipoDoc, varios.ClienteNumDoc, varios.ClienteNombre = "1", "00000000", "CLIENTES VARIOS"
	emitido(t, client, varios)
	nota := nueva(models.TipoNotaCredito, "FC01", 1, noviembre(5, 10), "118")
	nota.AfectadoID = &factura.ID
	emitido(t, client, nota)
	rechazada := nueva(models.TipoBoleta, "B001", 8, noviembre(6, 10), "25")
	rechazada.Estado = models.ComprobanteRechazado
	emitido(t, client, rechazada)
	interna := nueva(models.TipoNotaVenta, "NV01", 1, noviembre(6, 11), "30")
	interna.Estado = models.ComprobanteEmitido
	emitido(t, client, interna)
	emitido(t, client, nueva(models.TipoFactura, "F001", 42, time.Date(2026, 12, 1, 0, 30, 0, 0, models.Lima), "100"))
	deOtra := nueva(models.TipoFactura, "F002", 1, noviembre(7, 10), "200")
	deOtra.SucursalID = otra.ID
	emitido(t, client, deOtra)

	txt := api.Get("/api/libros/ventas?periodo=2026-11&formato=txt&sucursales=" + itoa(sucursal.ID)).AssertOK().
		AssertHeaderContains("Content-Disposition", "LE2000000000120261100140100001111.txt")
	ventas := lineasDe(t, txt.Body, 35)
	if len(ventas) != 4 {
		t.Fatalf("van la factura, la boleta, la nota y la rechazada (no la nota de venta, ni diciembre, ni la otra sucursal): %d", len(ventas))
	}
	f, b, nc, anulada := ventas[0], ventas[1], ventas[2], ventas[3]
	if f[0] != "20261100" || f[3] != "03/11/2026" || f[5] != "01" || f[6] != "F001" || f[7] != "41" ||
		f[9] != "6" || f[10] != "20100066603" || f[13] != "1000.00" || f[15] != "180.00" || f[24] != "1180.00" ||
		f[25] != "PEN" || f[34] != "1" {
		t.Fatalf("factura: %v", f)
	}
	if b[5] != "03" || b[9] != "" || b[10] != "" || b[11] != "CLIENTES VARIOS" || b[24] != "50.00" {
		t.Fatalf("boleta a clientes varios: %v", b)
	}
	if nc[5] != "07" || nc[24] != "-118.00" || nc[13] != "-100.00" || nc[27] != "03/11/2026" || nc[28] != "01" ||
		nc[29] != "F001" || nc[30] != "41" {
		t.Fatalf("nota de crédito: %v", nc)
	}
	if anulada[34] != "2" || anulada[24] != "0.00" {
		t.Fatalf("rechazada: %v", anulada)
	}
	todas := api.Get("/api/libros/ventas?periodo=2026-11").AssertOK()
	if n := len(lineasDe(t, todas.Body, 35)); n != 5 {
		t.Fatalf("sin elegir sucursal van todas: %d", n)
	}
	api.Get("/api/libros/ventas?periodo=2026-11&formato=csv").AssertOK().
		AssertHeaderContains("Content-Disposition", "registro-ventas-2026-11.csv").
		AssertSee("\xEF\xBB\xBFPeriodo;CUO;Correlativo;Fecha de emisión;")

	// Compras: la factura con detracción depositada, la que tuvo retención y una boleta; no la guía ni la anulada.
	ruc := "20123456789"
	proveedor := models.Proveedor{TipoDoc: "ruc", NumDoc: &ruc, RazonSocial: "Limpieza Total SAC", Rubro: "servicios", Activo: true}
	if err := model.Create(ctx, &proveedor); err != nil {
		t.Fatal(err)
	}
	compra := func(tipo, numero string, dia int, total string, cambiar func(*models.Compra)) {
		c := models.CompraDe(sucursal.ID, &proveedor.ID, tipo, &numero, date.Date{Year: 2026, Month: 11, Day: dia},
			models.CompraCredito, nil)
		c.Total, c.Estado = numeric.MustParse(total), models.CompraRegistrada
		if cambiar != nil {
			cambiar(&c)
		}
		if err := model.Create(ctx, &c); err != nil {
			t.Fatal(err)
		}
	}
	constancia, deposito := "000123456789", date.Date{Year: 2026, Month: 11, Day: 20}
	compra("factura", "F001-77", 2, "1180", func(c *models.Compra) {
		c.DetraccionCodigo, c.DetraccionMonto = new("037"), numeric.FromInt(142)
		c.DetraccionConstancia, c.DetraccionFecha = &constancia, &deposito
	})
	compra("factura", "E001-5", 4, "1000", func(c *models.Compra) { c.RetencionMonto = numeric.FromInt(30) })
	compra("boleta", "B001-3", 5, "35.50", nil)
	compra("guia", "G001-1", 5, "99", nil)
	compra("factura", "F001-78", 6, "500", func(c *models.Compra) { c.Estado = models.CompraAnulada })

	txt = api.Get("/api/libros/compras?periodo=2026-11").AssertOK().
		AssertHeaderContains("Content-Disposition", "LE2000000000120261100080100001111.txt")
	compras := lineasDe(t, txt.Body, 42)
	if len(compras) != 3 {
		t.Fatalf("compras: %d", len(compras))
	}
	d, r, bol := compras[0], compras[1], compras[2]
	if d[3] != "02/11/2026" || d[5] != "01" || d[6] != "F001" || d[8] != "77" || d[10] != "6" || d[11] != ruc ||
		d[13] != "1000.00" || d[14] != "180.00" || d[23] != "1180.00" || d[31] != "20/11/2026" || d[32] != constancia ||
		d[33] != "" || d[41] != "1" {
		t.Fatalf("con detracción: %v", d)
	}
	if r[33] != "1" || r[31] != "" {
		t.Fatalf("con retención: %v", r)
	}
	if bol[5] != "03" || bol[19] != "35.50" || bol[13] != "0.00" || bol[41] != "0" {
		t.Fatalf("boleta: %v", bol)
	}

	api.Get("/api/libros/diario?periodo=2026-11").AssertNotFound()
	vacio := api.Get("/api/libros/compras?periodo=2026-01").AssertOK().
		AssertHeaderContains("Content-Disposition", "LE2000000000120260100080100001011.txt")
	if vacio.Body != "" {
		t.Fatalf("enero no tiene compras: %q", vacio.Body)
	}
	api.Get("/libros?periodo=2026-11").AssertOK().AssertInertia("Libros/Index")
}
