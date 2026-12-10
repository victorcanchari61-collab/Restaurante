package feature_test

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// respuestaSunat arma lo que SUNAT contesta a sendBill: la constancia (CDR) zipeada con su código.
func respuestaSunat(t *testing.T, codigo, mensaje string) string {
	t.Helper()
	var zipeado bytes.Buffer
	z := zip.NewWriter(&zipeado)
	f, err := z.Create("R-20000000001-03-B001-1.xml")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte(`<ar:ApplicationResponse xmlns:ar="urn:oasis:names:specification:ubl:schema:xsd:ApplicationResponse-2" ` +
		`xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" ` +
		`xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">` +
		`<cac:DocumentResponse><cac:Response><cbc:ResponseCode>` + codigo + `</cbc:ResponseCode>` +
		`<cbc:Description>` + mensaje + `</cbc:Description></cac:Response></cac:DocumentResponse></ar:ApplicationResponse>`))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}

	return `<soap-env:Envelope xmlns:soap-env="http://schemas.xmlsoap.org/soap/envelope/"><soap-env:Body>` +
		`<br:sendBillResponse xmlns:br="http://service.sunat.gob.pe"><applicationResponse>` +
		base64.StdEncoding.EncodeToString(zipeado.Bytes()) +
		`</applicationResponse></br:sendBillResponse></soap-env:Body></soap-env:Envelope>`
}

// cuentaPorCobrar abre la mesa, pide dos platos de S/ 25 y pide la cuenta; devuelve la ruta del pedido.
func cuentaPorCobrar(t *testing.T, client *laraveltest.Client, mesero models.User, mesa models.Mesa, productoID int64) string {
	t.Helper()
	salon := client.ActingAs(&mesero).From("/pos")
	salon.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/pedidos/" + itoa(pedido.ID)
	salon.PostJSON(ruta+"/envios", map[string]any{"items": []map[string]any{{"producto_id": productoID, "cantidad": 2}}}).
		AssertRedirect(ruta)
	salon.PostJSON(ruta+"/cuenta", nil).AssertRedirectContains("/pedidos")

	return ruta
}

func comprobanteDe(t *testing.T, client *laraveltest.Client, tipo, serie string) models.Comprobante {
	t.Helper()
	c, err := model.Query[models.Comprobante]().WhereEq("tipo", tipo).WhereEq("serie", serie).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestCobroEmiteBoletasYFacturasEnSunat(t *testing.T) {
	client := tests.New(t)
	sunatCaido := false
	sunat := httpclienttest.New(client).Respond("e-beta.sunat.gob.pe/*", httpclienttest.AnswerFunc(
		func(req *httpclienttest.Request) httpclienttest.Answer {
			if sunatCaido {
				return httpclienttest.Text("Servicio no disponible").WithStatus(503)
			}
			return httpclienttest.Text(respuestaSunat(t, "0", "El comprobante ha sido aceptado"))
		},
	))

	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config")
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	cajero := userWithRole(t, client, models.RoleCajero,
		"caja.list", "caja.abrir", "pedido.cobrar", "comprobante.list", "comprobante.enviar")
	sucursal := client.Create(factories.Sucursal)
	area := crearArea(t, client, sucursal.ID, "Salón")
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")

	caja := client.ActingAs(&cajero).From("/caja")
	caja.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "100"}).AssertRedirect("/caja")

	// Sin facturación configurada solo se cobra sin comprobante.
	ruta := cuentaPorCobrar(t, client, mesero, crearMesa(t, client, area.ID, "1"), lomo.ID)
	boleta := map[string]any{
		"pagos":       []map[string]any{{"metodo": "tarjeta", "monto": "50"}},
		"comprobante": map[string]any{"tipo": models.TipoBoleta},
	}
	caja.PostJSON(ruta+"/cobro", boleta).AssertInvalid("comprobante.tipo")

	// El administrador configura la empresa en beta, genera un certificado de prueba y crea las series.
	config := client.ActingAs(&admin).From("/facturacion")
	empresa := map[string]any{
		"ruc": "20000000001", "razon_social": "Restaurante Demo SAC", "direccion": "Av. Larco 123", "ubigeo": "150122",
		"departamento": "Lima", "provincia": "Lima", "distrito": "Miraflores", "tasa_igv": "18",
		"entorno": "beta", "usuario_sol": "moddatos",
	}
	config.PutJSON("/facturacion", empresa).AssertInvalidMessage("clave_sol", "Escribe la clave SOL.")
	empresa["clave_sol"] = "moddatos"
	config.PutJSON("/facturacion", empresa).AssertRedirect("/facturacion")
	config.PostJSON("/facturacion/certificado", map[string]any{"prueba": true}).AssertRedirect("/facturacion")
	series := "/sucursales/" + itoa(sucursal.ID) + "/series"
	config.PostJSON(series, map[string]any{"tipo": models.TipoBoleta, "serie": "F001"}).
		AssertInvalidMessage("serie", "La serie de boleta se escribe como B001.")
	config.PostJSON(series, map[string]any{"tipo": models.TipoBoleta, "serie": "b001"}).AssertRedirect("/facturacion")
	config.PostJSON(series, map[string]any{"tipo": models.TipoFactura, "serie": "F001", "ultimo": 40}).AssertRedirect("/facturacion")
	config.PostJSON(series, map[string]any{"tipo": models.TipoNotaVenta, "serie": "NV01"}).AssertRedirect("/facturacion")
	client.AssertDatabaseHas("emisores", db.Values{"ruc": "20000000001", "usuario_sol": "MODDATOS", "entorno": "beta"})

	// Boleta a "clientes varios": se firma, SUNAT la acepta y queda su constancia.
	caja.PostJSON(ruta+"/cobro", boleta).AssertRedirect("/caja")
	b := comprobanteDe(t, client, models.TipoBoleta, "B001")
	if b.Numero != 1 || b.Estado != models.ComprobanteAceptado || b.ClienteNombre != "CLIENTES VARIOS" ||
		b.Total.String() != "50.00" || b.OpGravadas.String() != "42.37" || b.IGV.String() != "7.63" || b.CDR == nil {
		t.Fatalf("boleta: %+v", b)
	}
	sunat.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(string(req.Body), "<wsse:Username>20000000001MODDATOS</wsse:Username>")
	})
	archivos := "/comprobantes/" + itoa(b.ID) + "/archivos/"
	caja.Get(archivos + "xml").AssertOK()
	for _, formato := range []string{"ticket", "a4"} {
		caja.Get(archivos+formato).AssertOK().
			AssertHeader("Content-Type", "application/pdf").
			AssertHeaderContains("Content-Disposition", "inline").
			AssertSee("%PDF")
	}
	caja.Get(archivos + "otro").AssertNotFound()

	// La factura necesita RUC; con descuento, el IGV sale del monto ya descontado.
	ruta = cuentaPorCobrar(t, client, mesero, crearMesa(t, client, area.ID, "2"), lomo.ID)
	factura := map[string]any{
		"descuento":   "5",
		"pagos":       []map[string]any{{"metodo": "yape", "monto": "45"}},
		"comprobante": map[string]any{"tipo": models.TipoFactura, "cliente_num_doc": "12345678", "cliente_nombre": "Cliente SAC"},
	}
	caja.PostJSON(ruta+"/cobro", factura).
		AssertInvalidMessage("comprobante.cliente_num_doc", "La factura necesita el RUC del cliente (11 dígitos).")
	factura["comprobante"].(map[string]any)["cliente_num_doc"] = "20100066603"

	// Si SUNAT no responde, la cuenta igual se cobra y la factura queda para reenviar.
	sunatCaido = true
	caja.PostJSON(ruta+"/cobro", factura).AssertRedirect("/caja")
	f := comprobanteDe(t, client, models.TipoFactura, "F001")
	if f.Numero != 41 || f.Estado != models.ComprobanteError || f.Total.String() != "45.00" || f.IGV.String() != "6.86" {
		t.Fatalf("factura: %+v", f)
	}
	client.AssertDatabaseHas("pedidos", db.Values{"id": *f.PedidoID, "estado": models.PedidoPagado})
	// A quien se le factura queda en Clientes, para la próxima.
	clienteSAC, err := model.Query[models.Cliente]().WhereEq("num_doc", "20100066603").First(client.Context())
	if err != nil || clienteSAC.TipoDoc != "ruc" || clienteSAC.Nombre != "CLIENTE SAC" {
		t.Fatalf("cliente: %+v %v", clienteSAC, err)
	}
	client.AssertDatabaseHas("pedidos", db.Values{"id": *f.PedidoID, "cliente_id": clienteSAC.ID})

	sunatCaido = false
	caja.PostJSON("/comprobantes/"+itoa(f.ID)+"/envio", nil).AssertRedirect("/caja")
	client.AssertDatabaseHas("comprobantes", db.Values{"id": f.ID, "estado": models.ComprobanteAceptado, "sunat_codigo": "0"})
	caja.PostJSON("/comprobantes/"+itoa(f.ID)+"/envio", nil).
		AssertInvalidMessage("comprobante", "SUNAT ya respondió por este comprobante.")

	// La nota de venta no va a SUNAT.
	enviados := len(sunat.Sent())
	ruta = cuentaPorCobrar(t, client, mesero, crearMesa(t, client, area.ID, "3"), lomo.ID)
	caja.PostJSON(ruta+"/cobro", map[string]any{
		"pagos":       []map[string]any{{"metodo": "efectivo", "monto": "50"}},
		"comprobante": map[string]any{"tipo": models.TipoNotaVenta},
	}).AssertRedirect("/caja")
	client.AssertDatabaseHas("comprobantes", db.Values{"serie": "NV01", "numero": 1, "estado": models.ComprobanteEmitido})
	if len(sunat.Sent()) != enviados {
		t.Fatal("la nota de venta no debe enviarse a SUNAT")
	}

	caja.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/comprobantes").AssertOK().AssertJSONPath("data.0.serie", "NV01")
	caja.Get("/facturacion").AssertForbidden()
}

// facturacionBeta configura la empresa de pruebas de SUNAT y las series de la sucursal.
func facturacionBeta(t *testing.T, client *laraveltest.Client, admin models.User, sucursalID int64, series ...string) {
	t.Helper()
	config := client.ActingAs(&admin).From("/facturacion")
	config.PutJSON("/facturacion", map[string]any{
		"ruc": "20000000001", "razon_social": "Restaurante Demo SAC", "direccion": "Av. Larco 123", "ubigeo": "150122",
		"departamento": "Lima", "provincia": "Lima", "distrito": "Miraflores", "tasa_igv": "18",
		"entorno": "beta", "usuario_sol": "moddatos", "clave_sol": "moddatos",
	}).AssertRedirect("/facturacion")
	config.PostJSON("/facturacion/certificado", map[string]any{"prueba": true}).AssertRedirect("/facturacion")
	for i := 0; i+1 < len(series); i += 2 {
		config.PostJSON("/sucursales/"+itoa(sucursalID)+"/series", map[string]any{"tipo": series[i], "serie": series[i+1]}).
			AssertRedirect("/facturacion")
	}
}

func TestNotasDeCreditoYDebito(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("e-beta.sunat.gob.pe/*", httpclienttest.AnswerFunc(
		func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.Text(respuestaSunat(t, "0", "El comprobante ha sido aceptado"))
		},
	))

	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config", "comprobante.nota", "comprobante.list")
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	cajero := userWithRole(t, client, models.RoleCajero, "caja.list", "caja.abrir", "pedido.cobrar", "comprobante.list")
	sucursal := client.Create(factories.Sucursal)
	area := crearArea(t, client, sucursal.ID, "Salón")
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	facturacionBeta(t, client, admin, sucursal.ID,
		models.TipoBoleta, "B001", models.TipoNotaVenta, "NV01",
		models.TipoNotaCredito, "BC01", models.TipoNotaCredito, "FC01", models.TipoNotaDebito, "BD01")

	caja := client.ActingAs(&cajero).From("/caja")
	caja.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "100"}).AssertRedirect("/caja")
	cobrar := func(mesa, tipo string) models.Comprobante {
		ruta := cuentaPorCobrar(t, client, mesero, crearMesa(t, client, area.ID, mesa), lomo.ID)
		caja.PostJSON(ruta+"/cobro", map[string]any{
			"pagos":       []map[string]any{{"metodo": "efectivo", "monto": "50"}},
			"comprobante": map[string]any{"tipo": tipo},
		}).AssertRedirect("/caja")
		c, err := model.Query[models.Comprobante]().WhereEq("tipo", tipo).OrderByDesc("id").With("lineas").First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	boleta := cobrar("1", models.TipoBoleta)
	notas := "/comprobantes/" + itoa(boleta.ID) + "/notas"
	lomos := boleta.Lineas[0].ID

	caja.PostJSON(notas, map[string]any{"tipo": "07", "motivo": "01"}).AssertForbidden()

	// Devuelve uno de los dos lomos y saca el efectivo de la caja.
	oficina := client.ActingAs(&admin).From("/comprobantes")
	oficina.PostJSON(notas, map[string]any{"tipo": "07", "motivo": "02"}).
		AssertInvalidMessage("motivo", "El motivo no vale para esta nota.")
	oficina.PostJSON(notas, map[string]any{"tipo": "07", "motivo": "07"}).
		AssertInvalidMessage("items", "Indica qué platos corrige la nota.")
	devolucion := map[string]any{
		"tipo": "07", "motivo": "07", "descripcion": "Plato devuelto por el cliente", "caja": true,
		"items": []map[string]any{{"linea_id": lomos, "cantidad": "1", "precio_unitario": "25"}},
	}
	oficina.PostJSON(notas, devolucion).AssertRedirect("/comprobantes")
	nc := comprobanteDe(t, client, models.TipoNotaCredito, "BC01")
	if nc.Numero != 1 || nc.Estado != models.ComprobanteAceptado || nc.Total.String() != "25.00" ||
		*nc.AfectadoID != boleta.ID || nc.XML == nil || !strings.Contains(*nc.XML, "<CreditNote ") ||
		!strings.Contains(*nc.XML, "<cbc:ReferenceID>B001-1</cbc:ReferenceID>") {
		t.Fatalf("nota de crédito: %+v", nc)
	}
	client.AssertDatabaseHas("caja_movimientos", db.Values{"tipo": models.MovimientoEgreso, "concepto": "Devolución por nota de crédito BC01-1"})

	// Ya no se puede anular entera, ni devolver más de lo que queda.
	oficina.PostJSON(notas, map[string]any{"tipo": "07", "motivo": "01"}).
		AssertInvalidMessage("motivo", "Ya hay notas de crédito sobre B001-1: solo puedes emitir una parcial.")
	devolucion["items"] = []map[string]any{{"linea_id": lomos, "cantidad": "2", "precio_unitario": "25"}}
	oficina.PostJSON(notas, devolucion).
		AssertInvalidMessage("items", "Las notas de crédito no pueden pasar del total de B001-1: quedan S/ 25.00.")

	// Una nota de débito cobra un recargo; sobre una boleta va en la serie BD01.
	oficina.PostJSON(notas, map[string]any{
		"tipo": "08", "motivo": "03", "conceptos": []map[string]any{{"descripcion": "Recargo por servicio", "monto": "10"}},
	}).AssertRedirect("/comprobantes")
	nd := comprobanteDe(t, client, models.TipoNotaDebito, "BD01")
	if nd.Total.String() != "10.00" || nd.Estado != models.ComprobanteAceptado || !strings.Contains(*nd.XML, "<DebitNote ") {
		t.Fatalf("nota de débito: %+v", nd)
	}

	// La nota de venta no se corrige con notas electrónicas.
	nv := cobrar("2", models.TipoNotaVenta)
	oficina.PostJSON("/comprobantes/"+itoa(nv.ID)+"/notas", map[string]any{"tipo": "07", "motivo": "01"}).
		AssertInvalidMessage("tipo", "Las notas se emiten sobre una boleta o una factura.")

	oficina.Get("/comprobantes/"+itoa(nc.ID)+"/archivos/a4").AssertOK().AssertHeader("Content-Type", "application/pdf")
	oficina.PostJSON("/api/comprobantes/"+itoa(boleta.ID)+"/notas", map[string]any{"tipo": "07", "motivo": "06"}).
		AssertInvalid("motivo")

	// Las notas van en su propia lista; la de comprobantes solo trae boletas, facturas y notas de venta.
	base := "/api/sucursales/" + itoa(sucursal.ID)
	oficina.GetJSON(base+"/notas").AssertOK().
		AssertJSONPath("data.0.serie", "BD01").
		AssertJSONPath("data.0.afectado.serie", "B001")
	oficina.GetJSON(base+"/comprobantes").AssertOK().
		AssertJSONPath("data.0.serie", "NV01").
		AssertJSONPath("data.1.notas.0.afectado_id", boleta.ID)
	oficina.Get("/sucursales/" + itoa(sucursal.ID) + "/notas").AssertOK().AssertSee("BD01")
}
