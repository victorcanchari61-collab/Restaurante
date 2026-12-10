package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/alertas"
	"app/database/factories"
	"app/envivo"
	"app/models"
	"app/tests"
)

// salonQR arma una sucursal con una mesa y dos platos a la venta (25.00 cada uno).
type salonQR struct {
	sucursal models.Sucursal
	mesa     models.Mesa
	lomo     models.Producto
	gaseosa  models.Producto
}

func nuevoSalonQR(t *testing.T, client *laraveltest.Client) salonQR {
	t.Helper()
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "4")

	return salonQR{
		sucursal: sucursal,
		mesa:     recargarMesa(t, client, mesa.ID),
		lomo:     crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado"),
		gaseosa:  crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Bebidas").ID, "Inca Kola"),
	}
}

func recargarMesa(t *testing.T, client *laraveltest.Client, id int64) models.Mesa {
	t.Helper()
	mesa, err := model.Find[models.Mesa](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return mesa
}

func actualizar(t *testing.T, client *laraveltest.Client, tabla string, id int64, valores db.Values) {
	t.Helper()
	if _, err := db.Table(tabla).WhereEq("id", id).Update(client.Context(), valores); err != nil {
		t.Fatal(err)
	}
}

func (s salonQR) carta() string {
	return "/carta/" + *s.mesa.QrToken
}

func (s salonQR) pedido(items ...map[string]any) map[string]any {
	return map[string]any{"cliente": " Ana ", "items": items}
}

func plato(p models.Producto, cantidad int) map[string]any {
	return map[string]any{"producto_id": p.ID, "cantidad": cantidad}
}

func pedidoQR(t *testing.T, client *laraveltest.Client) models.PedidoQr {
	t.Helper()
	solicitud, err := model.Query[models.PedidoQr]().OrderByDesc("id").With("items").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return solicitud
}

func TestCartaQRPublicaPorToken(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	if s.mesa.QrToken == nil || len(*s.mesa.QrToken) < 20 || !s.mesa.QrActivo {
		t.Fatalf("la mesa nueva debe tener token activo: %+v", s.mesa)
	}
	inactivo := s.lomo
	inactivo.ID = 0
	inactivo.Nombre, inactivo.Activo = "Plato viejo", false
	crear(t, client, &inactivo)

	res := client.Get(s.carta()).AssertOK().AssertInertia("Carta/Show").
		AssertProp("acepta_pedidos", true).
		AssertProp("mesa.numero", "4").
		AssertProp("sucursal.nombre", s.sucursal.Nombre).
		AssertSee("Lomo saltado").AssertDontSee("Plato viejo")
	if carta := res.Prop[[]map[string]any]("carta"); len(carta) != 2 {
		t.Errorf("la carta debe traer 2 categorías con platos: %v", carta)
	}

	client.Get("/carta/NOEXISTE").AssertNotFound()

	// La carta general de la sucursal solo se ve: sin mesa, no acepta pedidos.
	sucursal, err := model.Find[models.Sucursal](client.Context(), s.sucursal.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/carta/"+*sucursal.CartaToken).AssertOK().AssertProp("acepta_pedidos", false).AssertProp("mesa", nil)
	client.PostJSON("/carta/"+*sucursal.CartaToken+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertNotFound()

	// Un QR apagado, o de una sucursal inactiva, no abre.
	actualizar(t, client, "mesas", s.mesa.ID, db.Values{"qr_activo": false})
	client.Get(s.carta()).AssertNotFound()
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertNotFound()
	actualizar(t, client, "mesas", s.mesa.ID, db.Values{"qr_activo": true})
	actualizar(t, client, "sucursales", s.sucursal.ID, db.Values{"activo": false})
	client.Get(s.carta()).AssertNotFound()
}

func TestClientePideDesdeLaCartaQR(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	pedidos := s.carta() + "/pedidos"

	client.PostJSON(pedidos, map[string]any{"items": []any{}}).AssertInvalidMessage("items", "Agrega al menos un plato.")
	client.PostJSON(pedidos, s.pedido(plato(s.lomo, models.MaxCantidadQR+1))).AssertInvalid("items.0.cantidad")
	client.PostJSON(pedidos, s.pedido(plato(s.lomo, 10), plato(s.gaseosa, 10), plato(s.lomo, 10), plato(s.gaseosa, 1))).
		AssertInvalidMessage("items", "Pide como máximo 30 platos a la vez.")
	client.PostJSON(pedidos, s.pedido(map[string]any{"producto_id": 9999, "cantidad": 1})).
		AssertInvalidMessage("items.0.producto_id", "Este plato ya no está disponible.")
	client.AssertDatabaseCount("pedidos_qr", 0)

	client.PostJSON(pedidos, s.pedido(plato(s.lomo, 2), map[string]any{
		"producto_id": s.gaseosa.ID, "cantidad": 1, "nota": "helada",
	})).AssertRedirectContains("/mi-pedido/")
	solicitud := pedidoQR(t, client)
	client.AssertDatabaseHas("pedidos_qr", db.Values{
		"id": solicitud.ID, "mesa_id": s.mesa.ID, "sucursal_id": s.sucursal.ID, "estado": "pendiente",
		"cliente_nombre": "Ana", "total": "75.00",
	})
	client.AssertDatabaseHas("pedido_qr_items", db.Values{"pedido_qr_id": solicitud.ID, "nombre": "Inca Kola", "nota": "helada"})
	// No llega a la cocina hasta que el personal lo confirme.
	client.AssertDatabaseCount("pedidos", 0)
	client.AssertDatabaseCount("pedido_items", 0)

	client.Get("/mi-pedido/"+solicitud.Codigo).AssertOK().AssertInertia("Carta/Pedido").
		AssertProp("pedido.estado", "pendiente").AssertProp("mesa.numero", "4").AssertSee("Lomo saltado")
	client.Get("/mi-pedido/NOEXISTE").AssertNotFound()

	// Una mesa no junta más de unos pocos pedidos sin confirmar.
	for range models.MaxPendientesQR - 1 {
		client.PostJSON(pedidos, s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
	}
	client.PostJSON(pedidos, s.pedido(plato(s.lomo, 1))).AssertInvalid("items")
	client.AssertDatabaseCount("pedidos_qr", models.MaxPendientesQR)
}

func TestCartaQRSoloParaVer(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	admin := userWithRole(t, client, models.RoleAdmin, "cartaqr.list", "cartaqr.edit")
	url := "/sucursales/" + itoa(s.sucursal.ID) + "/carta-qr"

	client.ActingAs(&admin).From(url).PutJSON(url, map[string]any{"carta_pedidos": false}).AssertRedirect(url)
	client.AssertDatabaseHas("sucursales", db.Values{"id": s.sucursal.ID, "carta_pedidos": false})

	client.Get(s.carta()).AssertOK().AssertProp("acepta_pedidos", false)
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).
		AssertInvalidMessage("items", "Esta carta no recibe pedidos por ahora: pídele al mozo.")
	client.AssertDatabaseCount("pedidos_qr", 0)
}

func TestPedidosDesdeLaCartaQRTienenLimitePorMinuto(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	pedidos := s.carta() + "/pedidos"

	for range models.PedidosQRPorMinuto {
		client.PostJSON(pedidos, map[string]any{"items": []any{}}).AssertInvalid("items")
	}
	client.PostJSON(pedidos, s.pedido(plato(s.lomo, 1))).AssertTooManyRequests()
	client.AssertDatabaseCount("pedidos_qr", 0)

	// Otro cliente (otra IP) sí puede, y el límite se recupera con el tiempo.
	client.WithIP("203.0.113.7").PostJSON(pedidos, s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
	client.Travel(2 * time.Minute)
	client.PostJSON(pedidos, s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
}

func TestElPedidoQRAvisaAlPersonalEnVivo(t *testing.T) {
	client := tests.New(t)
	avisos := broadcasttest.New(client)
	s := nuevoSalonQR(t, client)

	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")

	enviados := avisos.Named(envivo.Evento)
	if len(enviados) != 1 {
		t.Fatalf("se avisaron %d cambios, se esperaba 1", len(enviados))
	}
	if aviso := enviados[0].Payload(); aviso["modulo"] != "carta" {
		t.Errorf("el aviso fue %v", aviso)
	}
}

func TestMeseroConfirmaPedidoQREnUnaMesaLibre(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 2), plato(s.gaseosa, 1))).AssertRedirectContains("/mi-pedido/")
	solicitud := pedidoQR(t, client)
	api := client.ActingAs(&mesero)

	api.Get("/sucursales/"+itoa(s.sucursal.ID)+"/pedidos").AssertOK().
		AssertProp("pedidos_qr.0.id", float64(solicitud.ID)).
		AssertProp("pedidos_qr.0.mesa.numero", "4")
	api.GetJSON("/api/sucursales/"+itoa(s.sucursal.ID)+"/pedidos-qr").AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.items.0.nombre", "Lomo saltado")

	confirmar := "/pedidos-qr/" + itoa(solicitud.ID) + "/confirmacion"
	api.PostJSON(confirmar, map[string]any{"personas": 3}).AssertRedirect("/sucursales/" + itoa(s.sucursal.ID) + "/pedidos")

	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", s.mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "personas": 3, "rondas": 1, "total": "75.00", "estado": "abierto"})
	client.AssertDatabaseHas("pedido_items", db.Values{"pedido_id": pedido.ID, "nombre": "Lomo saltado", "cantidad": 2, "ronda": 1, "estado": "enviado"})
	client.AssertDatabaseHas("mesas", db.Values{"id": s.mesa.ID, "estado": "ocupada"})
	client.AssertDatabaseHas("pedidos_qr", db.Values{
		"id": solicitud.ID, "estado": "confirmado", "pedido_id": pedido.ID, "ronda": 1, "user_id": mesero.ID,
	})

	// No se confirma dos veces.
	api.PostJSON(confirmar, nil).AssertInvalidMessage("pedido", "Este pedido QR ya fue atendido.")
	client.AssertDatabaseCount("pedido_items", 2)

	// El cliente sigue su pedido a medida que la cocina avanza.
	estado := func() string {
		return client.Get("/mi-pedido/" + solicitud.Codigo).AssertOK().Prop[string]("pedido.estado")
	}
	if e := estado(); e != "confirmado" {
		t.Errorf("recién confirmado: %s", e)
	}
	marcar := func(nombre, estado string) {
		_, err := db.Table("pedido_items").WhereEq("pedido_id", pedido.ID).WhereEq("nombre", nombre).
			Update(client.Context(), db.Values{"estado": estado})
		if err != nil {
			t.Fatal(err)
		}
	}
	marcar("Lomo saltado", models.ItemPreparando)
	if e := estado(); e != "preparando" {
		t.Errorf("con un plato en preparación: %s", e)
	}
	marcar("Lomo saltado", models.ItemListo)
	marcar("Inca Kola", models.ItemListo)
	if e := estado(); e != "listo" {
		t.Errorf("con todo listo: %s", e)
	}
	marcar("Lomo saltado", models.ItemEntregado)
	marcar("Inca Kola", models.ItemEntregado)
	if e := estado(); e != "servido" {
		t.Errorf("con todo entregado: %s", e)
	}
}

func TestPedidoQRSeSumaAlPedidoAbiertoDeLaMesa(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	api := client.ActingAs(&mesero)
	api.PostJSON("/mesas/"+itoa(s.mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", s.mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{"items": []any{plato(s.gaseosa, 1)}}).
		AssertRedirect("/pedidos/" + itoa(pedido.ID))

	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
	solicitud := pedidoQR(t, client)

	api.PostJSON("/api/pedidos-qr/"+itoa(solicitud.ID)+"/confirmacion", nil).AssertCreated().
		AssertJSONPath("data.id", float64(pedido.ID)).AssertJSONCount("data.items", 2)
	client.AssertDatabaseCount("pedidos", 1)
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "personas": 2, "rondas": 2, "total": "50.00"})
	client.AssertDatabaseHas("pedido_items", db.Values{"pedido_id": pedido.ID, "nombre": "Lomo saltado", "ronda": 2})
	client.AssertDatabaseHas("pedidos_qr", db.Values{"id": solicitud.ID, "ronda": 2, "pedido_id": pedido.ID})

	// Con la cuenta pedida, la mesa ya no recibe platos: el pedido QR queda esperando.
	api.Post("/pedidos/"+itoa(pedido.ID)+"/cuenta", nil).AssertRedirect("/sucursales/" + itoa(s.sucursal.ID) + "/pedidos")
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
	otra := pedidoQR(t, client)
	api.PostJSON("/pedidos-qr/"+itoa(otra.ID)+"/confirmacion", nil).
		AssertInvalidMessage("pedido", "La mesa 4 ya pidió la cuenta: no recibe más platos.")
	client.AssertDatabaseHas("pedidos_qr", db.Values{"id": otra.ID, "estado": "pendiente"})
	client.AssertDatabaseCount("pedido_items", 2)
}

func TestMeseroRechazaPedidoQR(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
	solicitud := pedidoQR(t, client)
	rechazo := "/api/pedidos-qr/" + itoa(solicitud.ID) + "/rechazo"
	api := client.ActingAs(&mesero)

	api.PostJSON(rechazo, map[string]any{}).AssertInvalid("motivo")
	api.PostJSON(rechazo, map[string]any{"motivo": "No hay nadie en la mesa"}).AssertOK().
		AssertJSONPath("data.estado", "rechazado")
	client.AssertDatabaseHas("pedidos_qr", db.Values{"id": solicitud.ID, "estado": "rechazado", "motivo": "No hay nadie en la mesa"})
	client.AssertDatabaseCount("pedidos", 0)

	client.Get("/mi-pedido/"+solicitud.Codigo).AssertOK().
		AssertProp("pedido.estado", "rechazado").AssertProp("pedido.motivo", "No hay nadie en la mesa")
	api.PostJSON("/pedidos-qr/"+itoa(solicitud.ID)+"/confirmacion", nil).AssertInvalid("pedido")
	api.GetJSON("/api/sucursales/"+itoa(s.sucursal.ID)+"/pedidos-qr").AssertOK().AssertJSONCount("data", 0)
}

func TestPedidosQRSoloParaQuienAtiendeElSalon(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
	solicitud := pedidoQR(t, client)
	confirmar := "/api/pedidos-qr/" + itoa(solicitud.ID) + "/confirmacion"

	cocinero := userWithRole(t, client, models.RoleCocinero, "cocina.list")
	client.ActingAs(&cocinero).GetJSON("/api/sucursales/" + itoa(s.sucursal.ID) + "/pedidos-qr").AssertForbidden()
	client.ActingAs(&cocinero).PostJSON(confirmar, nil).AssertForbidden()
	client.ActingAs(&cocinero).PostJSON("/api/pedidos-qr/"+itoa(solicitud.ID)+"/rechazo", map[string]any{"motivo": "x"}).AssertForbidden()

	// Un mesero de otra sucursal no lo ve.
	ajeno := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	otra := client.Create(factories.Sucursal)
	asignarSucursal(t, client, &ajeno, otra.ID)
	client.ActingAs(&ajeno).PostJSON(confirmar, nil).AssertNotFound()
	client.AssertDatabaseHas("pedidos_qr", db.Values{"id": solicitud.ID, "estado": "pendiente"})
}

func TestCodigosQRDeLasMesas(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	admin := userWithRole(t, client, models.RoleAdmin, "cartaqr.list", "cartaqr.edit")
	soloVer := userWithRole(t, client, "Encargado", "cartaqr.list")
	pagina := "/sucursales/" + itoa(s.sucursal.ID) + "/carta-qr"
	viejo := *s.mesa.QrToken

	client.ActingAs(&admin).Get("/carta-qr").AssertRedirect(pagina)
	res := client.ActingAs(&admin).Get(pagina).AssertOK().AssertInertia("CartaQr/Index").
		AssertProp("areas.0.mesas.0.numero", "4")
	if url := res.Prop[string]("areas.0.mesas.0.url"); !strings.HasSuffix(url, "/carta/"+viejo) {
		t.Errorf("url de la mesa: %s", url)
	}
	if qr := res.Prop[string]("areas.0.mesas.0.qr"); !strings.HasPrefix(qr, "data:image/png;base64,") {
		t.Errorf("qr de la mesa: %.40s", qr)
	}
	if qr := res.Prop[string]("general.qr"); !strings.HasPrefix(qr, "data:image/png;base64,") {
		t.Errorf("qr general: %.40s", qr)
	}
	client.ActingAs(&admin).Get(pagina+"/hoja?area="+itoa(s.mesa.AreaID)).AssertOK().AssertInertia("CartaQr/Hoja").
		AssertProp("areas.0.mesas.0.numero", "4").AssertProp("sucursal.nombre", s.sucursal.Nombre)

	// Quien solo ve no regenera ni apaga.
	client.ActingAs(&soloVer).Get(pagina).AssertOK()
	client.ActingAs(&soloVer).PostJSON("/mesas/"+itoa(s.mesa.ID)+"/qr", nil).AssertForbidden()
	client.ActingAs(&soloVer).PutJSON(pagina, map[string]any{"carta_pedidos": false}).AssertForbidden()

	// Regenerar invalida el código anterior.
	client.ActingAs(&admin).From(pagina).Post("/mesas/"+itoa(s.mesa.ID)+"/qr", nil).AssertRedirect(pagina)
	nuevo := recargarMesa(t, client, s.mesa.ID)
	if *nuevo.QrToken == viejo {
		t.Fatal("el token no cambió")
	}
	client.Get("/carta/" + viejo).AssertNotFound()
	client.Get("/carta/" + *nuevo.QrToken).AssertOK()

	// Apagar el QR por la API.
	client.ActingAs(&admin).PutJSON("/api/mesas/"+itoa(s.mesa.ID)+"/qr", map[string]any{"qr_activo": false}).AssertOK().
		AssertJSONPath("data.qr_activo", false).AssertJSONMissingPath("data.qr_token")
	client.Get("/carta/" + *nuevo.QrToken).AssertNotFound()
}

func TestAlertaDePedidosQRPorConfirmar(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	cajero := userWithRole(t, client, "Cajero", "caja.list", "pedido.list")
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 1))).AssertRedirectContains("/mi-pedido/")
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.gaseosa, 1))).AssertRedirectContains("/mi-pedido/")

	lista := alertasDe(t, client, mesero)
	a := lista[alertas.PedidosQR+"@"+itoa(s.sucursal.ID)]
	if a.Cantidad != 2 || a.Severidad != alertas.Advertencia || a.Link != "/sucursales/"+itoa(s.sucursal.ID)+"/pedidos" {
		t.Errorf("pedidos QR = %+v", a)
	}
	client.ActingAs(&mesero).Get("/dashboard").AssertOK().AssertProp("avisos", map[string]int{"/pos": 2})

	if _, ok := alertasDe(t, client, cajero)[alertas.PedidosQR+"@"+itoa(s.sucursal.ID)]; ok {
		t.Error("quien no toma pedidos no debe ver la alerta")
	}

	client.ActingAs(&mesero).PostJSON("/api/pedidos-qr/"+itoa(pedidoQR(t, client).ID)+"/rechazo", map[string]any{"motivo": "Repetido"}).AssertOK()
	if a := alertasDe(t, client, mesero)[alertas.PedidosQR+"@"+itoa(s.sucursal.ID)]; a.Cantidad != 1 {
		t.Errorf("tras rechazar uno = %+v", a)
	}
}
