package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func proveedorRUC(t *testing.T, client *laraveltest.Client, ruc, nombre string, exento bool) models.Proveedor {
	t.Helper()
	p := models.Proveedor{TipoDoc: "ruc", NumDoc: &ruc, RazonSocial: nombre, Rubro: "servicios", Activo: true, ExentoRetencion: exento}
	if err := model.Create(client.Context(), &p); err != nil {
		t.Fatal(err)
	}
	asignarATodas(t, client, catalogo.Proveedores, p.ID)

	return p
}

func insumoSimple(t *testing.T, client *laraveltest.Client, nombre string) models.Insumo {
	t.Helper()
	i := models.Insumo{Nombre: nombre, Categoria: "limpieza", Unidad: "und", Activo: true}
	if err := model.Create(client.Context(), &i); err != nil {
		t.Fatal(err)
	}
	asignarATodas(t, client, catalogo.Insumos, i.ID)

	return i
}

func cuentaBancaria(t *testing.T, client *laraveltest.Client, nombre string) models.Cuenta {
	t.Helper()
	c := models.Cuenta{Nombre: nombre, Tipo: "banco", SaldoInicial: numeric.FromInt(5000), Activo: true}
	if err := model.Create(client.Context(), &c); err != nil {
		t.Fatal(err)
	}

	return c
}

func compraDe(proveedorID int64, tipo, numero, condicion string, insumoID int64, costo string, extra map[string]any) map[string]any {
	compra := map[string]any{
		"proveedor_id": proveedorID, "tipo_doc": tipo, "numero": numero, "condicion": condicion,
		"items": []map[string]any{{"insumo_id": insumoID, "cantidad": "1", "costo": costo}},
	}
	for k, v := range extra {
		compra[k] = v
	}

	return compra
}

func compraPorNumero(t *testing.T, client *laraveltest.Client, numero string) models.Compra {
	t.Helper()
	c, err := model.Query[models.Compra]().WhereEq("numero", numero).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestCompraConDetraccionSeparaElNetoDelDeposito(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"compra.list", "compra.create", "compra.pagar", "compra.anular", "porpagar.list")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	limpieza := proveedorRUC(t, client, "20123456789", "Limpieza Total SAC", false)
	servicio := insumoSimple(t, client, "Servicio de limpieza")
	bcp := cuentaBancaria(t, client, "BCP corriente")
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/compras"

	api.PostJSON(ruta, compraDe(limpieza.ID, "boleta", "B001-1", "credito", servicio.ID, "1180",
		map[string]any{"detraccion_codigo": "037"})).
		AssertInvalidMessage("detraccion_codigo", "Solo una compra con factura lleva detracción.")
	api.PostJSON(ruta, compraDe(limpieza.ID, "factura", "F001-1", "credito", servicio.ID, "700",
		map[string]any{"detraccion_codigo": "037"})).
		AssertInvalidMessage("detraccion_codigo", "La detracción de Demás servicios gravados con el IGV aplica desde S/ 700.00.")
	api.PostJSON(ruta, compraDe(limpieza.ID, "factura", "F001-1", "credito", servicio.ID, "1180",
		map[string]any{"detraccion_codigo": "999"})).AssertInvalid("detraccion_codigo")

	// 12 % de S/ 1,180 son S/ 141.60: el depósito se redondea a S/ 142 y al proveedor se le debe el resto.
	api.PostJSON(ruta, compraDe(limpieza.ID, "factura", "F001-1", "credito", servicio.ID, "1180",
		map[string]any{"detraccion_codigo": "037", "igv": "180"})).AssertCreated().
		AssertJSONPath("data.detraccion_monto", "142.00").
		AssertJSONPath("data.detraccion_porcentaje", "12.00").
		AssertJSONPath("data.igv", "180.00").
		AssertJSONPath("data.retencion_monto", "0.00")
	compra := compraPorNumero(t, client, "F001-1")
	if compra.Debe().String() != "1038.00" || compra.DetraccionPendiente().String() != "142.00" {
		t.Fatalf("debe %s, detracción %s", compra.Debe(), compra.DetraccionPendiente())
	}

	pagos := "/api/compras/" + itoa(compra.ID) + "/pagos"
	api.PostJSON(pagos, map[string]any{"metodo": "transferencia", "monto": "1039"}).AssertInvalid("monto")
	api.PostJSON(pagos, map[string]any{"metodo": "transferencia", "monto": "1038"}).AssertCreated()
	// Pagado el neto, sigue en cuentas por pagar por la detracción pendiente.
	api.GetJSON("/api/cuentas-por-pagar").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.detraccion_monto", "142.00").AssertJSONPath("data.0.pagado", "1038.00")

	deposito := "/api/compras/" + itoa(compra.ID) + "/detraccion"
	api.PostJSON(deposito, map[string]any{"cuenta_id": bcp.ID, "constancia": "12"}).AssertInvalid("constancia")
	api.PostJSON(deposito, map[string]any{"cuenta_id": bcp.ID, "constancia": "1234"}).AssertInvalidMessage("operacion", "Escribe el número de operación.")
	api.PostJSON(deposito, map[string]any{"cuenta_id": bcp.ID, "constancia": "000123456789", "operacion": "op 555"}).
		AssertCreated().AssertJSONPath("data.detraccion_constancia", "000123456789")
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{
		"cuenta_id": bcp.ID, "tipo": models.CuentaEgreso, "origen": models.OrigenDetraccion, "monto": "142.00",
		"operacion": "OP555", "concepto": "Detracción compra #" + itoa(compra.ID) + " · Limpieza Total SAC",
	})
	api.PostJSON(deposito, map[string]any{"cuenta_id": bcp.ID, "constancia": "000123456790", "operacion": "556"}).
		AssertInvalidMessage("constancia", "La detracción ya se depositó (constancia 000123456789).")
	api.GetJSON("/api/cuentas-por-pagar").AssertOK().AssertJSONCount("data", 0)

	// Al contado se paga solo el neto; anulada, el depósito se anula con ella.
	api.PostJSON(ruta, compraDe(limpieza.ID, "factura", "F001-2", "contado", servicio.ID, "2000", map[string]any{
		"detraccion_codigo": "022", "metodo": "transferencia", "cuenta_id": bcp.ID, "operacion": "777",
	})).AssertCreated().AssertJSONPath("data.detraccion_monto", "240.00").AssertJSONPath("data.pagado", "1760.00")
	contado := compraPorNumero(t, client, "F001-2")
	api.PostJSON("/api/compras/"+itoa(contado.ID)+"/detraccion", map[string]any{
		"cuenta_id": bcp.ID, "constancia": "99999", "operacion": "778",
	}).AssertCreated()
	api.PostJSON("/api/compras/"+itoa(contado.ID)+"/anulacion", map[string]any{"motivo": "Error"}).AssertOK()
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"operacion": "778", "estado": models.MovimientoAnulado})
	api.PostJSON("/api/compras/"+itoa(compra.ID)+"/retencion", map[string]any{"comprobante": "R001-1"}).
		AssertInvalidMessage("comprobante", "A esta compra no se le retuvo.")
}

func configurarEmpresa(t *testing.T, api *laraveltest.Client) {
	t.Helper()
	api.PutJSON("/api/facturacion", map[string]any{
		"ruc": "20000000001", "razon_social": "Restaurante Demo SAC", "direccion": "Av. Larco 123", "ubigeo": "150122",
		"departamento": "Lima", "provincia": "Lima", "distrito": "Miraflores", "tasa_igv": "18",
		"entorno": "beta", "usuario_sol": "moddatos", "clave_sol": "moddatos",
	}).AssertOK()
}

func TestRetencionDelAgenteDeRetencion(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config", "compra.list", "compra.create", "compra.pagar")
	cajero := userWithRole(t, client, models.RoleCajero, "compra.list")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	tributos := map[string]any{"agente_retencion": true, "retencion_tasa": "3", "retencion_minimo": "700",
		"cuenta_detracciones": "00-099-025344"}

	api.PutJSON("/api/facturacion/tributos", tributos).AssertInvalidMessage("cuenta_detracciones", "Primero guarda los datos de la empresa.")
	configurarEmpresa(t, api)
	client.ActingAs(&cajero).PutJSON("/api/facturacion/tributos", tributos).AssertForbidden()
	api.PutJSON("/api/facturacion/tributos", map[string]any{"cuenta_detracciones": "BN 123"}).AssertInvalid("cuenta_detracciones")
	api.PutJSON("/api/facturacion/tributos", tributos).AssertOK().
		AssertJSONPath("data.agente_retencion", true).AssertJSONPath("data.retencion_tasa", "3.00")

	carnes := proveedorRUC(t, client, "20999999991", "Carnes SAC", false)
	bueno := proveedorRUC(t, client, "20888888881", "Buen Contribuyente SAC", true)
	pollo := insumoSimple(t, client, "Pollo entero")
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/compras"
	contado := map[string]any{"metodo": "transferencia"}

	// Más de S/ 700 a un proveedor con RUC: se le retiene el 3 % y al contado se le paga el resto.
	api.PostJSON(ruta, compraDe(carnes.ID, "factura", "E001-5", "contado", pollo.ID, "1000", contado)).AssertCreated().
		AssertJSONPath("data.retencion_monto", "30.00").AssertJSONPath("data.retencion_porcentaje", "3.00").
		AssertJSONPath("data.pagado", "970.00")
	// Justo S/ 700 no pasa el mínimo; tampoco una boleta, un proveedor exceptuado ni una compra con detracción.
	sinRetencion := map[string]map[string]any{
		"E001-6": compraDe(carnes.ID, "factura", "E001-6", "contado", pollo.ID, "700", contado),
		"B001-7": compraDe(carnes.ID, "boleta", "B001-7", "contado", pollo.ID, "1000", contado),
		"E002-8": compraDe(bueno.ID, "factura", "E002-8", "contado", pollo.ID, "1000", contado),
		"E001-9": compraDe(carnes.ID, "factura", "E001-9", "credito", pollo.ID, "1000", map[string]any{"detraccion_codigo": "014"}),
	}
	for numero, compra := range sinRetencion {
		api.PostJSON(ruta, compra).AssertCreated().AssertJSONPath("data.retencion_monto", "0.00")
		if numero == "E001-9" {
			client.AssertDatabaseHas("compras", db.Values{"numero": numero, "detraccion_monto": "40.00"})
		}
	}

	retenida := compraPorNumero(t, client, "E001-5")
	retencion := "/api/compras/" + itoa(retenida.ID) + "/retencion"
	api.PostJSON(retencion, map[string]any{"comprobante": "F001-1"}).AssertInvalid("comprobante")
	api.PostJSON(retencion, map[string]any{"comprobante": "r001-15"}).AssertOK().
		AssertJSONPath("data.retencion_comprobante", "R001-15")
	otra := compraPorNumero(t, client, "E001-6")
	api.PostJSON("/api/compras/"+itoa(otra.ID)+"/retencion", map[string]any{"comprobante": "R001-15"}).
		AssertInvalid("comprobante")
}

func TestCatalogoDeDetracciones(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config")
	cajero := userWithRole(t, client, models.RoleCajero, "caja.list")
	api := client.ActingAs(&admin)

	api.GetJSON("/api/detracciones").AssertOK().AssertJSONPath("data.0.codigo", "001")
	codigo, err := model.Query[models.DetraccionCodigo]().WhereEq("codigo", "037").First(client.Context())
	if err != nil || codigo.Porcentaje.String() != "12.00" || codigo.Minimo.String() != "700.00" {
		t.Fatalf("037: %+v %v", codigo, err)
	}

	nuevo := map[string]any{"codigo": "099", "descripcion": "Servicio nuevo", "porcentaje": "9", "minimo": "700", "activo": true}
	client.ActingAs(&cajero).PostJSON("/api/detracciones", nuevo).AssertForbidden()
	api.PostJSON("/api/detracciones", map[string]any{"codigo": "37", "descripcion": "", "porcentaje": "120"}).
		AssertInvalid("codigo", "descripcion", "porcentaje")
	api.PostJSON("/api/detracciones", map[string]any{"codigo": "037", "descripcion": "Otra", "porcentaje": "10"}).
		AssertInvalidMessage("codigo", "Ese código ya está en el catálogo.")
	api.PostJSON("/api/detracciones", nuevo).AssertCreated().AssertJSONPath("data.porcentaje", "9.00")
	nuevo["porcentaje"] = "10"
	api.PutJSON("/api/detracciones/"+itoa(codigo.ID), map[string]any{
		"codigo": "037", "descripcion": codigo.Descripcion, "porcentaje": "12", "minimo": "500", "activo": true,
	}).AssertOK().AssertJSONPath("data.minimo", "500.00")
	creado, _ := model.Query[models.DetraccionCodigo]().WhereEq("codigo", "099").First(client.Context())
	api.DeleteJSON("/api/detracciones/" + itoa(creado.ID)).AssertNoContent()
	client.AssertDatabaseMissing("detraccion_codigos", db.Values{"codigo": "099"})
	api.Get("/facturacion").AssertOK().AssertInertia("Facturacion/Index")
}

func TestFacturaConDetraccionAlCobrar(t *testing.T) {
	client := tests.New(t)
	sunat := httpclienttest.New(client).Respond("e-beta.sunat.gob.pe/*", httpclienttest.AnswerFunc(
		func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.Text(respuestaSunat(t, "0", "El comprobante ha sido aceptado"))
		},
	))
	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config", "pedido.cobrar", "caja.list")
	sucursal := client.Create(factories.Sucursal)
	facturacionBeta(t, client, admin, sucursal.ID, models.TipoFactura, "F001", models.TipoBoleta, "B001")
	ctx := client.Context()
	api := client.ActingAs(&admin)
	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}
	if err := model.Create(ctx, &caja); err != nil {
		t.Fatal(err)
	}

	// Un catering de S/ 1,500 para una empresa.
	catering := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Eventos").ID, "Catering 50 personas")
	cobro := pedidoPorCobrar(t, client, sucursal.ID, admin.ID, "1500")
	pedidoID, _ := numeric.Parse(strings.Split(cobro, "/")[3])
	item := models.PedidoItem{PedidoID: int64(pedidoID.Float64()), ProductoID: catering.ID, Nombre: catering.Nombre,
		Precio: numeric.FromInt(1500), Cantidad: 1, Ronda: 1, Estado: models.ItemEntregado}
	if err := model.Create(ctx, &item); err != nil {
		t.Fatal(err)
	}
	factura := func(tipo, codigo string) map[string]any {
		return map[string]any{
			"pagos": []map[string]any{{"metodo": "transferencia", "monto": "1500"}},
			"comprobante": map[string]any{"tipo": tipo, "cliente_num_doc": "20100066603", "cliente_nombre": "Cliente SAC",
				"detraccion_codigo": codigo},
		}
	}

	api.PostJSON(cobro, factura(models.TipoFactura, "037")).
		AssertInvalidMessage("comprobante.detraccion_codigo", "Configura la cuenta de detracciones del Banco de la Nación (Configuración › Facturación).")
	api.PutJSON("/api/facturacion/tributos", map[string]any{"cuenta_detracciones": "00-099-025344", "retencion_tasa": "3", "retencion_minimo": "700"}).
		AssertOK()
	api.PostJSON(cobro, factura(models.TipoBoleta, "037")).
		AssertInvalidMessage("comprobante.detraccion_codigo", "Solo una factura puede ir con detracción.")
	api.PostJSON(cobro, factura(models.TipoFactura, "037")).AssertOK()

	f := comprobanteDe(t, client, models.TipoFactura, "F001")
	if f.DetraccionMonto.String() != "180.00" || *f.DetraccionCodigo != "037" || *f.DetraccionCuenta != "00-099-025344" ||
		f.Estado != models.ComprobanteAceptado {
		t.Fatalf("factura: %+v", f)
	}
	for _, parte := range []string{
		`<cbc:InvoiceTypeCode listID="1001">01</cbc:InvoiceTypeCode>`,
		`<cbc:Note languageLocaleID="2006">Operación sujeta a detracción</cbc:Note>`,
		`<cac:PayeeFinancialAccount><cbc:ID>00-099-025344</cbc:ID></cac:PayeeFinancialAccount>`,
		`<cbc:PaymentMeansID>037</cbc:PaymentMeansID><cbc:PaymentPercent>12.00</cbc:PaymentPercent><cbc:Amount currencyID="PEN">180.00</cbc:Amount>`,
	} {
		if !strings.Contains(*f.XML, parte) {
			t.Fatalf("al XML le falta %s", parte)
		}
	}
	if len(sunat.Sent()) == 0 {
		t.Fatal("la factura debe enviarse a SUNAT")
	}
}
