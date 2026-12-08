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
	lomo := crearProducto(t, client, crearCategoria(t, client, "Fondos").ID, "Lomo saltado")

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
