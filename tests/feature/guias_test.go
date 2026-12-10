package feature_test

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"time"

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

var permisosGuia = []string{"guia.list", "guia.create", "guia.emitir", "guia.anular", "guia.recibir",
	"facturacion.config", "stock.movimiento"}

// sunatGRE simula la API REST de guías: da el token, recibe la guía con un ticket y, al consultar el
// ticket, contesta lo que diga respuesta (una constancia, un error o "aún en proceso").
type sunatGRE struct {
	fake      *httpclienttest.Fake
	respuesta httpclienttest.Answer
}

func fingirSunatGRE(client *laraveltest.Client) *sunatGRE {
	s := &sunatGRE{}
	s.fake = httpclienttest.New(client).PreventStrayRequests().Respond("gre-test.nubefact.com/*", httpclienttest.AnswerFunc(
		func(req *httpclienttest.Request) httpclienttest.Answer {
			switch {
			case strings.Contains(req.URL, "/oauth2/token"):
				return httpclienttest.JSON(map[string]any{"access_token": "token-de-prueba", "expires_in": 3600})
			case req.Method == "POST":
				return httpclienttest.JSON(map[string]any{"numTicket": "ticket-123"})
			default:
				return s.respuesta
			}
		},
	))

	return s
}

// cdrGuia arma la constancia zipeada (en base64) que SUNAT devuelve al consultar el ticket.
func cdrGuia(t *testing.T, codigo, mensaje string) httpclienttest.Answer {
	t.Helper()
	var zipeado bytes.Buffer
	z := zip.NewWriter(&zipeado)
	f, err := z.Create("R-20000000001-09-T001-1.xml")
	if err != nil {
		t.Fatal(err)
	}
	f.Write([]byte(`<ar:ApplicationResponse xmlns:ar="urn:oasis:names:specification:ubl:schema:xsd:ApplicationResponse-2" ` +
		`xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" ` +
		`xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">` +
		`<cac:DocumentResponse><cac:Response><cbc:ResponseCode>` + codigo + `</cbc:ResponseCode>` +
		`<cbc:Description>` + mensaje + `</cbc:Description></cac:Response>` +
		`<cac:DocumentReference><cbc:DocumentDescription>https://e-factura.sunat.gob.pe/v1/contribuyente/gre/comprobantes/descargaqr?hashqr=abc</cbc:DocumentDescription></cac:DocumentReference>` +
		`</cac:DocumentResponse></ar:ApplicationResponse>`))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}

	return httpclienttest.JSON(map[string]any{"codRespuesta": "0", "indCdrGenerado": "1",
		"arcCdr": base64.StdEncoding.EncodeToString(zipeado.Bytes())})
}

// configurarGRE deja la empresa lista para emitir guías en beta, con la serie T001 en la sucursal.
func configurarGRE(t *testing.T, client *laraveltest.Client, admin models.User, sucursalID int64) {
	t.Helper()
	facturacionBeta(t, client, admin, sucursalID, models.TipoGuia, "T001")
	client.ActingAs(&admin).From("/facturacion").PutJSON("/facturacion/gre", map[string]any{
		"gre_client_id": "cliente-prueba", "gre_client_secret": "secreto-prueba",
	}).AssertRedirect("/facturacion")
}

func manana() string {
	return time.Now().In(models.Lima).AddDate(0, 0, 1).Format("2006-01-02")
}

// trasladoPropio lleva insumos de la sucursal al destino en el vehículo de la empresa.
func trasladoPropio(destinoID int64, items ...map[string]any) map[string]any {
	return map[string]any{
		"traslado_en": manana(), "motivo": "04", "modalidad": "02",
		"conductor_doc": "12345678", "conductor_nombres": "Juan", "conductor_apellidos": "Pérez Rojas",
		"conductor_licencia": "Q12345678", "vehiculo_placa": "abc-123",
		"peso_bruto": "25.5", "peso_unidad": "KGM", "bultos": 3,
		"partida_ubigeo": "150122", "partida_direccion": "Av. Larco 123", "partida_codigo": "0000",
		"destino_sucursal_id": destinoID,
		"llegada_ubigeo":      "150131", "llegada_direccion": "Av. Conquistadores 456", "llegada_codigo": "0001",
		"mover_stock": true, "items": items,
	}
}

func ultimaGuia(t *testing.T, client *laraveltest.Client) models.Guia {
	t.Helper()
	g, err := model.Query[models.Guia]().OrderByDesc("id").With("items").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return g
}

// stockEn dice si el insumo tiene en la sucursal la cantidad esperada (sin fila, es 0).
func stockEn(t *testing.T, client *laraveltest.Client, sucursalID, insumoID int64, esperado string) bool {
	t.Helper()
	cantidad := numeric.MustParse("0")
	s, err := model.Query[models.InsumoStock]().WhereEq("sucursal_id", sucursalID).WhereEq("insumo_id", insumoID).First(client.Context())
	if err == nil {
		cantidad = s.Cantidad
	}

	return cantidad.Equal(numeric.MustParse(esperado))
}

func TestGuiaEntreLocalesSeAceptaYMueveElStockAlRecibirla(t *testing.T) {
	client := tests.New(t)
	sunat := fingirSunatGRE(client)

	admin := userWithRole(t, client, models.RoleAdmin, permisosGuia...)
	origen := client.Create(factories.Sucursal)
	destino := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	asignar(t, client, catalogo.Insumos, origen.ID, arroz.ID)
	conStock(t, client, &admin, origen.ID, arroz, "50")

	web := client.ActingAs(&admin).From("/sucursales/" + itoa(origen.ID) + "/guias")
	web.PostJSON("/sucursales/"+itoa(origen.ID)+"/guias", trasladoPropio(destino.ID,
		map[string]any{"insumo_id": arroz.ID, "cantidad": "20"},
	)).AssertUnprocessable().AssertInvalidMessage("motivo", "Primero configura los datos de la empresa (Configuración › Facturación).")

	facturacionBeta(t, client, admin, origen.ID, models.TipoGuia, "T001")
	web.PostJSON("/sucursales/"+itoa(origen.ID)+"/guias", trasladoPropio(destino.ID,
		map[string]any{"insumo_id": arroz.ID, "cantidad": "20"},
	)).AssertRedirect("/sucursales/" + itoa(origen.ID) + "/guias")

	g := ultimaGuia(t, client)
	if g.Estado != models.GuiaBorrador || g.Serie != nil || g.DestinatarioNumDoc != "20000000001" || *g.VehiculoPlaca != "ABC123" ||
		!g.MoverStock || len(g.Items) != 1 || g.Items[0].Unidad != "KGM" || g.Items[0].Descripcion != "Arroz" {
		t.Fatalf("borrador: %+v", g)
	}
	guia := "/guias/" + itoa(g.ID)

	// Sin las credenciales de la API no se emite (ni se gasta el número).
	web.PostJSON(guia+"/envio", nil).AssertUnprocessable().AssertInvalid("guia")
	sunat.fake.AssertNothingSent()
	client.ActingAs(&admin).From("/facturacion").PutJSON("/facturacion/gre", map[string]any{
		"gre_client_id": "cliente-prueba", "gre_client_secret": "secreto-prueba",
	}).AssertRedirect("/facturacion")

	sunat.respuesta = cdrGuia(t, "0", "La Guia numero T001-1, ha sido aceptada")
	web.PostJSON(guia+"/envio", nil).AssertRedirect("/sucursales/" + itoa(origen.ID) + "/guias")

	g = ultimaGuia(t, client)
	if g.Estado != models.GuiaAceptada || *g.Serie != "T001" || *g.Numero != 1 || *g.Ticket != "ticket-123" || g.CDR == nil ||
		g.XML == nil || !strings.Contains(*g.SunatQR, "descargaqr") || *g.Entorno != "beta" {
		t.Fatalf("emitida: %+v", g)
	}
	sunat.fake.AssertSent(func(req *httpclienttest.Request) bool {
		datos := req.Data()
		return strings.Contains(req.URL, "/clientessol/cliente-prueba/oauth2/token") && datos["client_secret"] == "secreto-prueba" &&
			datos["username"] == "20000000001MODDATOS" && datos["password"] == "moddatos"
	})
	sunat.fake.AssertSent(func(req *httpclienttest.Request) bool {
		cuerpo, _ := req.JSON[struct {
			Archivo struct {
				Nombre string `json:"nomArchivo"`
				Zip    string `json:"arcGreZip"`
				Hash   string `json:"hashZip"`
			} `json:"archivo"`
		}]()
		return strings.HasSuffix(req.URL, "/contribuyente/gem/comprobantes/20000000001-09-T001-1") &&
			req.HasHeader("Authorization", "Bearer token-de-prueba") &&
			cuerpo.Archivo.Nombre == "20000000001-09-T001-1.zip" && cuerpo.Archivo.Zip != "" && len(cuerpo.Archivo.Hash) == 64
	})

	// Lo que viaja sigue contado en el origen hasta que el destino lo recibe.
	if !stockEn(t, client, origen.ID, arroz.ID, "50") || !stockEn(t, client, destino.ID, arroz.ID, "0") {
		t.Fatal("el stock no debe moverse al emitir")
	}
	web.PostJSON(guia+"/anulacion", nil).AssertUnprocessable().AssertInvalid("guia")

	// El destino no usaba el arroz: al recibirlo queda asignado.
	client.AssertDatabaseMissing("insumo_sucursal", map[string]any{"insumo_id": arroz.ID, "sucursal_id": destino.ID})
	recepcion := client.ActingAs(&admin).From("/sucursales/" + itoa(destino.ID) + "/guias")
	recepcion.PostJSON(guia+"/recepcion", nil).AssertRedirect("/sucursales/" + itoa(destino.ID) + "/guias")
	if !stockEn(t, client, origen.ID, arroz.ID, "30") || !stockEn(t, client, destino.ID, arroz.ID, "20") {
		t.Fatal("el traslado debe sacar 20 kg del origen y meterlos al destino")
	}
	client.AssertDatabaseHas("insumo_sucursal", map[string]any{"insumo_id": arroz.ID, "sucursal_id": destino.ID})
	client.AssertDatabaseHas("inventario_movimientos", map[string]any{"sucursal_id": destino.ID, "insumo_id": arroz.ID,
		"tipo": models.MovEntrada, "motivo": "Guía T001-1"})
	recepcion.PostJSON(guia+"/recepcion", nil).AssertUnprocessable().AssertInvalidMessage("guia", "La guía ya se recibió.")

	// El destino la ve en su lista; los archivos se descargan.
	client.ActingAs(&admin).GetJSON("/api/sucursales/"+itoa(destino.ID)+"/guias").AssertOK().
		AssertJSONPath("data.0.documento", "T001-1").AssertJSONPath("data.0.estado", "aceptada")
	for _, archivo := range []string{"a4", "ticket", "xml", "cdr"} {
		web.Get(guia + "/archivos/" + archivo).AssertOK()
	}
	web.Get(guia + "/archivos/zip").AssertNotFound()
}

func TestGuiaRechazadaSeAnulaYElCorrelativoSigue(t *testing.T) {
	client := tests.New(t)
	sunat := fingirSunatGRE(client)

	admin := userWithRole(t, client, models.RoleAdmin, permisosGuia...)
	sucursal := client.Create(factories.Sucursal)
	configurarGRE(t, client, admin, sucursal.ID)

	api := client.ActingAs(&admin)
	devolucion := map[string]any{
		"traslado_en": manana(), "motivo": "06", "modalidad": "01",
		"transportista_ruc": "20512345678", "transportista_nombre": "Transportes Rápidos SAC", "transportista_mtc": "1500123CNG",
		"peso_bruto": "10", "peso_unidad": "KGM",
		"partida_ubigeo": "150122", "partida_direccion": "Av. Larco 123",
		"llegada_ubigeo": "150101", "llegada_direccion": "Jr. Lampa 100",
		"destinatario_tipo_doc": "6", "destinatario_num_doc": "20100066603", "destinatario_nombre": "Proveedor SAC",
		"doc_tipo": "01", "doc_numero": "F001-15", "doc_ruc": "20100066603",
		"items": []map[string]any{{"descripcion": "Cajas de botellas", "unidad": "BX", "cantidad": "4"}},
	}
	emitir := func() models.Guia {
		id := int64(api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/guias", devolucion).AssertCreated().
			JSON[struct {
			Data struct {
				ID int64 `json:"id"`
			} `json:"data"`
		}]().Data.ID)
		api.PostJSON("/api/guias/"+itoa(id)+"/envio", nil).AssertOK()
		return ultimaGuia(t, client)
	}

	// SUNAT aún procesa: la guía queda enviada y avisa en las alertas.
	sunat.respuesta = httpclienttest.JSON(map[string]any{"codRespuesta": "98"})
	g := emitir()
	if g.Estado != models.GuiaEnviada || *g.Numero != 1 {
		t.Fatalf("en proceso: %+v", g)
	}
	if _, ok := alertasDe(t, client, admin)["guias_pendientes@"+itoa(sucursal.ID)]; !ok {
		t.Fatal("falta la alerta de guías sin respuesta")
	}
	api.PostJSON("/api/guias/"+itoa(g.ID)+"/anulacion", nil).AssertUnprocessable().AssertInvalid("guia")

	// Si no se puede preguntar, sigue esperando; luego SUNAT la rechaza.
	sunat.respuesta = httpclienttest.Text("caído").WithStatus(503)
	api.PostJSON("/api/guias/"+itoa(g.ID)+"/consulta", nil).AssertOK().AssertJSONPath("data.estado", "enviada")
	sunat.respuesta = httpclienttest.JSON(map[string]any{"codRespuesta": "99",
		"error": map[string]any{"numError": "2554", "desError": "El ubigeo no es válido"}})
	api.PostJSON("/api/guias/"+itoa(g.ID)+"/consulta", nil).AssertOK().
		AssertJSONPath("data.estado", "rechazada").AssertJSONPath("data.sunat_codigo", "2554")
	alertas := alertasDe(t, client, admin)
	if _, ok := alertas["guias_rechazadas@"+itoa(sucursal.ID)]; !ok {
		t.Fatal("falta la alerta de guías rechazadas")
	}
	if _, ok := alertas["guias_pendientes@"+itoa(sucursal.ID)]; ok {
		t.Fatal("la rechazada ya no espera respuesta")
	}

	api.PostJSON("/api/guias/"+itoa(g.ID)+"/anulacion", map[string]any{"motivo": "Ubigeo errado"}).AssertOK().
		AssertJSONPath("data.estado", "anulada")
	client.AssertDatabaseHas("guias", map[string]any{"id": g.ID, "estado": "anulada", "motivo_anulacion": "Ubigeo errado"})

	// El número no se reutiliza: la siguiente es la T001-2.
	sunat.respuesta = cdrGuia(t, "0", "Aceptada")
	g = emitir()
	if g.Estado != models.GuiaAceptada || *g.Numero != 2 || *g.DocRUC != "20100066603" || g.Items[0].Unidad != "BX" {
		t.Fatalf("segunda guía: %+v", g)
	}
	api.PostJSON("/api/guias/"+itoa(g.ID)+"/envio", nil).AssertUnprocessable().AssertInvalid("guia")
	api.PostJSON("/api/guias/"+itoa(g.ID)+"/recepcion", nil).AssertUnprocessable().
		AssertInvalidMessage("guia", "Solo se reciben los traslados entre sucursales de la empresa.")
	api.GetJSON("/api/guias/"+itoa(g.ID)).AssertOK().AssertJSONPath("data.documento", "T001-2").
		AssertJSONPath("data.transportista_ruc", "20512345678")
}

func TestGuiaValidaDocumentosPesoYPuntos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosGuia...)
	sucursal := client.Create(factories.Sucursal)
	destino := client.Create(factories.Sucursal)
	configurarGRE(t, client, admin, sucursal.ID)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	asignar(t, client, catalogo.Insumos, sucursal.ID, arroz.ID)
	pescado := insumoConCosto(t, client, "Pescado", "kg", "20")
	asignar(t, client, catalogo.Insumos, destino.ID, pescado.ID)
	proveedor := crear(t, client, &models.Proveedor{TipoDoc: "ruc", RazonSocial: "Mariscos SAC", Rubro: "otro", Activo: true})
	asignar(t, client, catalogo.Proveedores, destino.ID, proveedor.ID)

	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/guias"
	api := client.ActingAs(&admin)
	con := func(cambios map[string]any) map[string]any {
		datos := trasladoPropio(destino.ID, map[string]any{"insumo_id": arroz.ID, "cantidad": "2"})
		for k, v := range cambios {
			datos[k] = v
		}
		return datos
	}

	api.PostJSON(ruta, con(map[string]any{"conductor_doc": "1234", "vehiculo_placa": "A1", "partida_ubigeo": "15012",
		"llegada_codigo": "1", "conductor_licencia": "", "motivo": "99"})).AssertUnprocessable().
		AssertInvalidMessage("conductor_doc", "El DNI del conductor tiene 8 dígitos.").
		AssertInvalidMessage("vehiculo_placa", "La placa tiene de 6 a 8 letras y números, como ABC123 o ABC-123.").
		AssertInvalidMessage("partida_ubigeo", "El ubigeo tiene 6 dígitos.").
		AssertInvalid("llegada_codigo", "conductor_licencia", "motivo")
	api.PostJSON(ruta, con(map[string]any{"modalidad": "01"})).AssertUnprocessable().
		AssertInvalid("transportista_ruc", "transportista_nombre")
	api.PostJSON(ruta, con(map[string]any{"modalidad": "01", "transportista_ruc": "30512345678", "transportista_nombre": "X"})).
		AssertUnprocessable().AssertInvalidMessage("transportista_ruc", "El RUC del transportista tiene 11 dígitos.")
	api.PostJSON(ruta, con(map[string]any{"peso_bruto": "0"})).AssertUnprocessable().
		AssertInvalidMessage("peso_bruto", "El peso bruto debe ser mayor que 0.")
	api.PostJSON(ruta, con(map[string]any{"traslado_en": time.Now().In(models.Lima).AddDate(0, 0, -1).Format("2006-01-02")})).
		AssertUnprocessable().AssertInvalidMessage("traslado_en", "El traslado no puede empezar antes de hoy.")
	api.PostJSON(ruta, con(map[string]any{"destino_sucursal_id": sucursal.ID})).AssertUnprocessable().
		AssertInvalidMessage("destino_sucursal_id", "Elige otra sucursal: la guía sale de esta.")
	api.PostJSON(ruta, con(map[string]any{"llegada_ubigeo": "150122", "llegada_direccion": "av. larco 123"})).
		AssertUnprocessable().AssertInvalidMessage("llegada_direccion", "El punto de llegada debe ser distinto del de partida.")
	api.PostJSON(ruta, con(map[string]any{"items": []map[string]any{}})).AssertUnprocessable().
		AssertInvalidMessage("items", "Agrega al menos un bien.")
	// El insumo y el proveedor deben ser de la sucursal de origen.
	api.PostJSON(ruta, con(map[string]any{"items": []map[string]any{{"insumo_id": pescado.ID, "cantidad": "1"}}})).
		AssertUnprocessable().AssertInvalidMessage("items.0.insumo_id", "Ese insumo no está asignado a esta sucursal.")
	api.PostJSON(ruta, con(map[string]any{"motivo": "06", "proveedor_id": proveedor.ID, "destinatario_tipo_doc": "6",
		"destinatario_num_doc": "20111111111", "destinatario_nombre": "Mariscos SAC", "mover_stock": false})).
		AssertUnprocessable().AssertInvalidMessage("proveedor_id", "Ese proveedor no está asignado a esta sucursal.")
	api.PostJSON(ruta, con(map[string]any{"items": []map[string]any{{"descripcion": "Mesa", "cantidad": "1"}}})).
		AssertUnprocessable().AssertInvalidMessage("items.0.insumo_id", "Para mover el stock, todos los bienes deben ser insumos.")
	api.PostJSON(ruta, con(map[string]any{"motivo": "01", "destinatario_tipo_doc": "1", "destinatario_num_doc": "123",
		"destinatario_nombre": "Cliente"})).AssertUnprocessable().
		AssertInvalidMessage("destinatario_num_doc", "El número de documento del destinatario no es válido.")

	// Un borrador se edita y se elimina; emitido, ya no.
	id := int64(api.PostJSON(ruta, con(nil)).AssertCreated().JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID)
	api.PutJSON("/api/guias/"+itoa(id), con(map[string]any{"peso_bruto": "30", "items": []map[string]any{
		{"insumo_id": arroz.ID, "cantidad": "3"}, {"insumo_id": arroz.ID, "cantidad": "1"},
	}})).AssertOK().AssertJSONPath("data.peso_bruto", "30.000")
	client.AssertDatabaseCount("guia_items", 2)
	api.DeleteJSON("/api/guias/" + itoa(id)).AssertNoContent()
	client.AssertDatabaseMissing("guias", map[string]any{"id": id})
}

func TestGuiaPermisosYSucursales(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosGuia...)
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	configurarGRE(t, client, admin, sucursal.ID)

	lector := userWithRole(t, client, "Almacenero", "guia.list")
	ajeno := userWithRole(t, client, "Encargado", permisosGuia...)
	if _, err := model.Query[models.User]().WhereEq("id", ajeno.ID).Update(client.Context(), db.Values{"sucursal_id": otra.ID}); err != nil {
		t.Fatal(err)
	}
	ajeno.SucursalID = &otra.ID

	datos := map[string]any{
		"traslado_en": manana(), "motivo": "13", "motivo_descripcion": "Exhibición", "modalidad": "02",
		"conductor_doc": "12345678", "conductor_nombres": "Juan", "conductor_apellidos": "Pérez",
		"conductor_licencia": "Q12345678", "vehiculo_placa": "ABC123", "peso_bruto": "1", "peso_unidad": "KGM",
		"partida_ubigeo": "150122", "partida_direccion": "Av. Larco 123",
		"llegada_ubigeo": "150101", "llegada_direccion": "Jr. Lampa 100",
		"destinatario_tipo_doc": "1", "destinatario_num_doc": "12345678", "destinatario_nombre": "Ana Díaz",
		"items": []map[string]any{{"descripcion": "Vitrina", "cantidad": "1", "unidad": "NIU"}},
	}
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/guias"
	client.ActingAs(&lector).PostJSON(ruta, datos).AssertForbidden()
	client.ActingAs(&admin).PostJSON(ruta, datos).AssertCreated()
	g := ultimaGuia(t, client)

	client.ActingAs(&lector).GetJSON(ruta).AssertOK().AssertJSONPath("data.0.motivo_descripcion", "Exhibición")
	client.ActingAs(&lector).PostJSON("/api/guias/"+itoa(g.ID)+"/envio", nil).AssertForbidden()
	client.ActingAs(&lector).PostJSON("/api/guias/"+itoa(g.ID)+"/anulacion", nil).AssertForbidden()
	client.ActingAs(&ajeno).GetJSON("/api/guias/" + itoa(g.ID)).AssertNotFound()
	client.ActingAs(&ajeno).DeleteJSON("/api/guias/" + itoa(g.ID)).AssertNotFound()

	client.ActingAs(&admin).Get("/guias").AssertRedirectContains("/guias")
	client.ActingAs(&admin).Get("/sucursales/"+itoa(sucursal.ID)+"/guias").AssertOK().AssertInertia("Guias/Index").
		AssertProp("empresa.lista", true)
	client.ActingAs(&lector).Get("/facturacion").AssertForbidden()
}

func TestSerieDeGuiasYDatosSunatDeLaSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config", "sucursal.edit")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)

	series := "/api/sucursales/" + itoa(sucursal.ID) + "/series"
	api.PostJSON(series, map[string]any{"tipo": "09", "serie": "F001"}).AssertUnprocessable().AssertInvalid("serie")
	api.PostJSON(series, map[string]any{"tipo": "09", "serie": "T001"}).AssertCreated()

	ruta := "/api/sucursales/" + itoa(sucursal.ID)
	datos := map[string]any{"nombre": "Miraflores", "direccion": "Av. Larco 123", "impuesto": "18.00", "activo": true,
		"ubigeo": "1501", "codigo_establecimiento": "1"}
	api.PutJSON(ruta, datos).AssertUnprocessable().
		AssertInvalidMessage("ubigeo", "El ubigeo tiene 6 dígitos.").AssertInvalid("codigo_establecimiento")
	datos["ubigeo"], datos["codigo_establecimiento"] = "150122", "0001"
	api.PutJSON(ruta, datos).AssertOK().AssertJSONPath("data.ubigeo", "150122").
		AssertJSONPath("data.codigo_establecimiento", "0001")
}
