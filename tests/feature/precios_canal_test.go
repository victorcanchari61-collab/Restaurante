package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/promos"
	"app/tests"
)

// abrirLlevar abre un pedido para llevar o delivery en la sucursal y lo devuelve.
func abrirLlevar(t *testing.T, client *laraveltest.Client, user models.User, sucursalID int64, tipo string) models.Pedido {
	t.Helper()
	cuerpo := map[string]any{"tipo": tipo, "cliente_nombre": "Luis", "telefono": "999888777", "direccion": "Av. Sol 1"}
	id := client.ActingAs(&user).PostJSON("/api/sucursales/"+itoa(sucursalID)+"/llevar", cuerpo).
		AssertCreated().JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID
	pedido, err := model.Find[models.Pedido](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return pedido
}

// precioEnCarta busca el precio del plato en la prop carta (categorías con sus productos).
func precioEnCarta(res *webtest.Response, nombre string) string {
	for _, c := range res.Prop[[]map[string]any]("carta") {
		productos, _ := c["productos"].([]any)
		for _, p := range productos {
			if p := p.(map[string]any); p["nombre"] == nombre {
				precio, _ := p["precio"].(string)
				return precio
			}
		}
	}

	return ""
}

func enviar(t *testing.T, client *laraveltest.Client, user models.User, pedido models.Pedido, items ...map[string]any) {
	t.Helper()
	client.ActingAs(&user).PostJSON("/api/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{"items": items}).AssertCreated()
}

func itemsDe(t *testing.T, client *laraveltest.Client, pedidoID int64) []models.PedidoItem {
	t.Helper()
	items, err := model.Query[models.PedidoItem]().WhereEq("pedido_id", pedidoID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return items
}

func TestPrecioPorCanalSeResuelveEnElServidor(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.list", "producto.edit", "pedido.list", "pedido.create")
	s := nuevoSalonQR(t, client)
	opcion := map[string]int64{}
	queso := crearGrupo(t, client, s.sucursal.ID, "Adicionales", 0, 1, false, opcion, "Queso", "3")
	if err := model.Attach(client.Context(), &s.lomo, "modificadores", queso.ID); err != nil {
		t.Fatal(err)
	}
	api := client.ActingAs(&admin)
	producto := map[string]any{
		"categoria_id": s.lomo.CategoriaID, "nombre": "Lomo saltado", "precio": "25.00", "activo": true,
		"precios": map[string]any{"llevar": "-1", "delivery": "abc"},
	}

	api.PutJSON("/api/productos/"+itoa(s.lomo.ID), producto).AssertInvalid("precios.llevar", "precios.delivery")
	producto["precios"] = map[string]any{"llevar": "28", "delivery": "30.5", "qr": "27"}
	api.PutJSON("/api/productos/"+itoa(s.lomo.ID), producto).AssertOK().
		AssertJSONPath("data.precio_llevar", "28.00").
		AssertJSONPath("data.precio_delivery", "30.50").
		AssertJSONPath("data.precio_qr", "27.00")
	// Sin la clave, los precios por canal no cambian; null vuelve al del salón.
	delete(producto, "precios")
	api.PutJSON("/api/productos/"+itoa(s.lomo.ID), producto).AssertOK().AssertJSONPath("data.precio_llevar", "28.00")
	producto["precios"] = map[string]any{"llevar": "28", "delivery": "30.5", "qr": nil}
	api.PutJSON("/api/productos/"+itoa(s.lomo.ID), producto).AssertOK().AssertJSONPath("data.precio_qr", nil)
	actualizar(t, client, "productos", s.lomo.ID, db.Values{"precio_qr": "27.00"})

	// Cada canal cobra su precio (más los extras), aunque el cliente mande otro.
	lomo := map[string]any{"producto_id": s.lomo.ID, "cantidad": 1, "precio": "1.00", "opciones": []int64{opcion["Queso"]}}
	salon := abrirMesa(t, client, admin, s.mesa)
	enviar(t, client, admin, salon, lomo)
	llevar := abrirLlevar(t, client, admin, s.sucursal.ID, models.PedidoParaLlevar)
	enviar(t, client, admin, llevar, lomo)
	delivery := abrirLlevar(t, client, admin, s.sucursal.ID, models.PedidoDelivery)
	enviar(t, client, admin, delivery, lomo)

	for _, c := range []struct {
		pedido        models.Pedido
		precio, canal string
	}{{salon, "28.00", "mesa"}, {llevar, "31.00", "llevar"}, {delivery, "33.50", "delivery"}} {
		item := itemsDe(t, client, c.pedido.ID)[0]
		if item.Precio.String() != c.precio || item.Canal == nil || *item.Canal != c.canal {
			t.Errorf("pedido %s: plato a %s por %v, se esperaba %s por %s", c.pedido.Tipo, item.Precio, item.Canal, c.precio, c.canal)
		}
	}

	// El POS muestra la carta con el precio del canal del pedido.
	if p := precioEnCarta(api.Get("/pedidos/"+itoa(llevar.ID)).AssertOK(), "Lomo saltado"); p != "28.00" {
		t.Errorf("carta del POS para llevar: %s", p)
	}
	if p := precioEnCarta(api.Get("/pedidos/"+itoa(salon.ID)).AssertOK(), "Lomo saltado"); p != "25.00" {
		t.Errorf("carta del POS en el salón: %s", p)
	}

	// La carta QR muestra y cobra su precio; al confirmarse, el plato entra por el canal QR.
	if p := precioEnCarta(client.Get(s.carta()).AssertOK(), "Lomo saltado"); p != "27.00" {
		t.Errorf("carta QR: %s", p)
	}
	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(s.lomo, 2))).AssertRedirectContains("/mi-pedido/")
	solicitud := pedidoQR(t, client)
	if solicitud.Items[0].Precio.String() != "27.00" || solicitud.Total.String() != "54.00" {
		t.Fatalf("pedido QR: plato a %s, total %s", solicitud.Items[0].Precio, solicitud.Total)
	}
	api.PostJSON("/pedidos-qr/"+itoa(solicitud.ID)+"/confirmacion", nil).AssertRedirect("/sucursales/" + itoa(s.sucursal.ID) + "/pedidos")
	client.AssertDatabaseHas("pedido_items", db.Values{"pedido_id": salon.ID, "ronda": 2, "precio": "27.00", "canal": "qr"})
	client.AssertDatabaseHas("pedidos", db.Values{"id": salon.ID, "total": "82.00"})
}

func TestHappyHourVentanaDeHorasYCruceDeMedianoche(t *testing.T) {
	sucursal := int64(1)
	// Diciembre 2026: el 11 es viernes y el 14 lunes.
	a := func(dia, hora, minuto int) time.Time {
		return time.Date(2026, 12, dia, hora, minuto, 0, 0, models.Lima)
	}
	tarde := models.Promocion{Activo: true, Dias: new("1,2,3,4,5"), HoraDesde: new("17:00"), HoraHasta: new("19:00")}

	for _, c := range []struct {
		nombre string
		cuando time.Time
		vale   bool
	}{
		{"lunes 16:59", a(14, 16, 59), false},
		{"lunes 17:00", a(14, 17, 0), true},
		{"lunes 18:59", a(14, 18, 59), true},
		{"lunes 19:00", a(14, 19, 0), false},
		{"sábado 17:30", a(12, 17, 30), false},
		{"lunes 17:30 en UTC", a(14, 17, 30).UTC(), true},
	} {
		if promos.Vigente(tarde, sucursal, models.CanalMesa, c.cuando) != c.vale {
			t.Errorf("17:00–19:00 de lunes a viernes, %s: se esperaba %v", c.nombre, c.vale)
		}
	}

	// Viernes 22:00–02:00: la madrugada del sábado es parte del viernes; la del viernes, del jueves.
	noche := models.Promocion{Activo: true, Dias: new("5"), HoraDesde: new("22:00"), HoraHasta: new("02:00")}
	for _, c := range []struct {
		nombre string
		cuando time.Time
		vale   bool
	}{
		{"viernes 21:59", a(11, 21, 59), false},
		{"viernes 22:00", a(11, 22, 0), true},
		{"viernes 23:59", a(11, 23, 59), true},
		{"sábado 00:00", a(12, 0, 0), true},
		{"sábado 01:59", a(12, 1, 59), true},
		{"sábado 02:00", a(12, 2, 0), false},
		{"viernes 01:30", a(11, 1, 30), false},
		{"sábado 22:30", a(12, 22, 30), false},
	} {
		if promos.Vigente(noche, sucursal, models.CanalMesa, c.cuando) != c.vale {
			t.Errorf("viernes 22:00–02:00, %s: se esperaba %v", c.nombre, c.vale)
		}
	}

	// Las fechas también se miran con el día en que empezó el horario.
	noche.Hasta = new(date.Of(a(11, 0, 0)))
	if !promos.Vigente(noche, sucursal, models.CanalMesa, a(12, 1, 0)) {
		t.Error("hasta el viernes: la madrugada del sábado aún vale")
	}
	noche.Desde, noche.Hasta = new(date.Of(a(12, 0, 0))), nil
	if promos.Vigente(noche, sucursal, models.CanalMesa, a(12, 1, 0)) {
		t.Error("desde el sábado: la madrugada del sábado es del viernes, no vale")
	}

	// Canales, sucursal y apagada.
	soloSalon := tarde
	soloSalon.Canales = new("mesa,qr")
	if promos.Vigente(soloSalon, sucursal, models.CanalLlevar, a(14, 18, 0)) || !promos.Vigente(soloSalon, sucursal, models.CanalQR, a(14, 18, 0)) {
		t.Error("solo salón y QR")
	}
	otra := tarde
	otra.SucursalID = new(int64(2))
	apagada := tarde
	apagada.Activo = false
	if promos.Vigente(otra, sucursal, models.CanalMesa, a(14, 18, 0)) || promos.Vigente(apagada, sucursal, models.CanalMesa, a(14, 18, 0)) {
		t.Error("una promoción de otra sucursal o apagada no vale")
	}
}

func TestHappyHourSeAplicaAlPedirYCuadraElComprobante(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "promocion.create", "pedido.list", "pedido.create",
		"pedido.cuenta", "caja.list", "caja.abrir", "pedido.cobrar")
	sucursal := client.Create(factories.Sucursal)
	mesa := recargarMesa(t, client, crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1").ID)
	bebidas := crearCategoria(t, client, sucursal.ID, "Bebidas")
	cerveza := platoConPrecio(t, client, bebidas.ID, "Cerveza", "10.00")
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	opcion := map[string]int64{}
	huevo := crearGrupo(t, client, sucursal.ID, "Adicionales", 0, 1, false, opcion, "Huevo", "3")
	if err := model.Attach(client.Context(), &lomo, "modificadores", huevo.ID); err != nil {
		t.Fatal(err)
	}
	api := client.ActingAs(&admin)
	promo := func(campos map[string]any) map[string]any {
		cuerpo := map[string]any{"nombre": "Happy hour", "sucursal_id": sucursal.ID, "hora_desde": "17:00",
			"hora_hasta": "20:00", "activo": true}
		for k, v := range campos {
			cuerpo[k] = v
		}
		return cuerpo
	}

	api.PostJSON("/api/promociones", promo(map[string]any{"tipo": "precio_fijo", "alcance": "todo", "precio": "20"})).
		AssertInvalidMessage("alcance", "Un precio fijo es para una categoría o un producto, no para toda la carta.")
	api.PostJSON("/api/promociones", promo(map[string]any{"tipo": "precio_fijo", "alcance": "producto", "producto_id": lomo.ID})).
		AssertInvalid("precio")
	api.PostJSON("/api/promociones", promo(map[string]any{"tipo": "regalo", "alcance": "todo", "canales": []string{"mesa", "uber"}})).
		AssertInvalid("tipo", "canales.1")
	api.PostJSON("/api/promociones", promo(map[string]any{"tipo": "dos_por_uno", "alcance": "todo", "hora_hasta": "17:00"})).
		AssertInvalidMessage("hora_hasta", "La hora final es igual a la inicial.")

	api.PostJSON("/api/promociones", promo(map[string]any{"nombre": "Cerveza 2x1", "tipo": "dos_por_uno",
		"alcance": "categoria", "categoria_id": bebidas.ID, "canales": []string{"mesa"}})).AssertCreated().
		AssertJSONPath("data.tipo", "dos_por_uno").AssertJSONPath("data.canales", "mesa")
	api.PostJSON("/api/promociones", promo(map[string]any{"nombre": "Lomo a S/ 20", "tipo": "precio_fijo",
		"alcance": "producto", "producto_id": lomo.ID, "precio": "20"})).AssertCreated().AssertJSONPath("data.precio", "20.00")
	api.PostJSON("/api/promociones", promo(map[string]any{"nombre": "Para llevar -10%", "porcentaje": "10",
		"alcance": "todo", "canales": []string{"llevar"}})).AssertCreated().AssertJSONPath("data.tipo", "porcentaje")

	// Lunes 18:00 en Lima.
	client.TravelTo(time.Date(2026, 12, 14, 18, 0, 0, 0, models.Lima))
	pedido := abrirMesa(t, client, admin, mesa)
	enviar(t, client, admin, pedido,
		map[string]any{"producto_id": cerveza.ID, "cantidad": 1},
		map[string]any{"producto_id": lomo.ID, "cantidad": 1, "opciones": []int64{opcion["Huevo"]}})
	// El lomo sale a S/ 20 más el huevo; la cerveza sola aún no tiene pareja.
	items := itemsDe(t, client, pedido.ID)
	if items[0].PromocionDescuento.String() != "0.00" || items[0].Promocion != nil ||
		items[1].PromocionDescuento.String() != "5.00" || *items[1].Promocion != "Lomo a S/ 20" {
		t.Fatalf("primera ronda: %v %v / %v %v", items[0].Promocion, items[0].PromocionDescuento, items[1].Promocion, items[1].PromocionDescuento)
	}

	// Otra cerveza en la siguiente ronda completa el 2x1: lo regalado se reparte en el par.
	client.TravelTo(time.Date(2026, 12, 14, 19, 59, 0, 0, models.Lima))
	enviar(t, client, admin, pedido, map[string]any{"producto_id": cerveza.ID, "cantidad": 1})
	// Ya fuera del horario, no hay promoción.
	client.TravelTo(time.Date(2026, 12, 14, 20, 0, 0, 0, models.Lima))
	enviar(t, client, admin, pedido, map[string]any{"producto_id": cerveza.ID, "cantidad": 2})

	items = itemsDe(t, client, pedido.ID)
	esperado := []string{"5.00", "5.00", "5.00", "0.00"}
	for i, item := range items {
		if item.PromocionDescuento.String() != esperado[i] {
			t.Errorf("plato %d (%s, ronda %d): rebaja %s, se esperaba %s", i, item.Nombre, item.Ronda, item.PromocionDescuento, esperado[i])
		}
	}
	api.Get("/pedidos/"+itoa(pedido.ID)).AssertOK().AssertProp("pedido.items.1.promocion", "Lomo a S/ 20")
	api.GetJSON("/api/pedidos/"+itoa(pedido.ID)+"/descuentos").AssertOK().
		AssertJSONPath("data.promocion", "15.00").
		AssertJSONPath("data.promociones.0.nombre", "Cerveza 2x1").
		AssertJSONPath("data.promociones.0.monto", "10.00").
		AssertJSONPath("data.promociones.1.monto", "5.00")

	// Cobro: 10 + 28 + 10 + 20 = 68, menos 15 de promociones y 3 a mano: 50.
	serie := models.Serie{SucursalID: sucursal.ID, Tipo: models.TipoNotaVenta, Serie: "NV01"}
	if err := model.Create(client.Context(), &serie); err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/pedidos/"+itoa(pedido.ID)+"/cuenta", nil).AssertOK()
	caja := api.From("/caja")
	caja.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "0"}).AssertRedirect("/caja")
	caja.PostJSON("/pedidos/"+itoa(pedido.ID)+"/cobro", map[string]any{
		"pagos":       []map[string]any{{"metodo": "efectivo", "monto": "50"}},
		"descuento":   "3",
		"comprobante": map[string]any{"tipo": models.TipoNotaVenta},
	}).AssertRedirect("/caja")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "estado": models.PedidoPagado, "total": "68.00",
		"promocion_descuento": "15.00", "descuento": "18.00"})

	c, err := model.Query[models.Comprobante]().WhereEq("pedido_id", pedido.ID).With("lineas").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	var suma, igv numeric.Decimal
	for _, l := range c.Lineas {
		suma = suma.Add(l.Total)
		igv = igv.Add(l.IGV)
		if l.Total.Sign() <= 0 {
			t.Errorf("línea %s en S/ %s", l.Descripcion, l.Total)
		}
	}
	if c.Total.String() != "50.00" || suma.String() != "50.00" || c.OpGravadas.Add(c.IGV).String() != "50.00" || igv.String() != c.IGV.String() {
		t.Fatalf("comprobante: total %s, líneas %s, gravadas %s + IGV %s", c.Total, suma, c.OpGravadas, c.IGV)
	}
	// La línea del lomo ya va con su rebaja (28 − 5 = 23) antes de repartir los 3 a mano.
	lomoLinea := c.Lineas[1]
	if lomoLinea.Descripcion != "Lomo saltado (+Huevo)" || lomoLinea.Total.Cmp(numeric.MustParse("23")) >= 0 ||
		lomoLinea.Total.Cmp(numeric.MustParse("21")) <= 0 {
		t.Errorf("línea del lomo: %s por %s", lomoLinea.Descripcion, lomoLinea.Total)
	}

	// Para llevar a la misma hora: el 2x1 es solo de salón, pero el 10% de llevar sí toca.
	client.TravelTo(time.Date(2026, 12, 14, 18, 0, 0, 0, models.Lima))
	llevar := abrirLlevar(t, client, admin, sucursal.ID, models.PedidoParaLlevar)
	enviar(t, client, admin, llevar, map[string]any{"producto_id": cerveza.ID, "cantidad": 2})
	client.AssertDatabaseHas("pedido_items", db.Values{"pedido_id": llevar.ID, "promocion": "Para llevar -10%",
		"promocion_descuento": "2.00", "canal": "llevar"})
}

func TestCopiarCartaCopiaModificadoresCombosYPreciosPorCanal(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := userWithRole(t, client, models.RoleAdmin, "producto.copiar")
	origen := client.Create(factories.Sucursal)
	destino := client.Create(factories.Sucursal)
	entradas := crearCategoria(t, client, origen.ID, "Entradas")
	fondos := crearCategoria(t, client, origen.ID, "Fondos")
	causa := crearProducto(t, client, entradas.ID, "Causa")
	tequenos := crearProducto(t, client, entradas.ID, "Tequeños")
	lomo := crearProducto(t, client, fondos.ID, "Lomo saltado")
	actualizar(t, client, "productos", lomo.ID, db.Values{"precio_llevar": "28.00", "precio_qr": "26.50"})
	menu := crearProducto(t, client, fondos.ID, "Menú ejecutivo")
	actualizar(t, client, "productos", menu.ID, db.Values{"tipo": models.ProductoCombo, "dias": "1,2,3,4,5",
		"hora_desde": "12:00", "hora_hasta": "16:00", "precio_delivery": "22.00"})
	for _, c := range []models.ComboComponente{
		{ComboID: menu.ID, Grupo: "Entrada", Orden: 0, ProductoID: causa.ID},
		{ComboID: menu.ID, Grupo: "Entrada", Orden: 0, ProductoID: tequenos.ID, Extra: numeric.MustParse("2.00")},
		{ComboID: menu.ID, Grupo: "Fondo", Orden: 1, ProductoID: lomo.ID},
	} {
		crear(t, client, &c)
	}
	queso := models.Insumo{Nombre: "Queso", Categoria: "cocina", Unidad: "kg", Activo: true}
	crear(t, client, &queso)
	asignar(t, client, catalogo.Insumos, origen.ID, queso.ID)
	opcion := map[string]int64{}
	termino := crearGrupo(t, client, origen.ID, "Término", 1, 1, true, opcion, "3/4", "0", "Bien cocido", "0")
	adicional := crearGrupo(t, client, origen.ID, "Adicionales", 0, 2, false, opcion, "Queso", "3")
	actualizar(t, client, "modificador_opciones", opcion["Queso"], db.Values{"insumo_id": queso.ID, "cantidad": "0.050"})
	if err := model.Attach(ctx, &lomo, "modificadores", termino.ID, adicional.ID); err != nil {
		t.Fatal(err)
	}
	// El destino ya tiene sus tequeños (se respetan y el combo los usa) y su propio grupo Término.
	propios := crearProducto(t, client, crearCategoria(t, client, destino.ID, "Piqueos").ID, "Tequeños")
	suyo := crearGrupo(t, client, destino.ID, "término", 1, 1, true, map[string]int64{}, "Jugoso", "0")

	ruta := "/api/sucursales/" + itoa(destino.ID) + "/carta-copia"
	client.ActingAs(&admin).PostJSON(ruta, map[string]any{"origen_id": origen.ID}).AssertCreated().
		AssertJSONPath("data.productos", 3).
		AssertJSONPath("data.omitidos", 1).
		AssertJSONPath("data.modificadores", 1).
		AssertJSONPath("data.combos", 1)

	lomoCopia, err := model.Query[models.Producto]().WhereEq("sucursal_id", destino.ID).WhereEq("nombre", "Lomo saltado").
		With("modificadores.opciones").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if lomoCopia.PrecioLlevar == nil || lomoCopia.PrecioLlevar.String() != "28.00" || lomoCopia.PrecioQr.String() != "26.50" ||
		lomoCopia.PrecioDelivery != nil {
		t.Errorf("precios por canal del lomo: %v %v %v", lomoCopia.PrecioLlevar, lomoCopia.PrecioDelivery, lomoCopia.PrecioQr)
	}
	grupos := map[string]models.ModificadorGrupo{}
	for _, g := range lomoCopia.Modificadores {
		grupos[g.Nombre] = g
	}
	if grupos["término"].ID != suyo.ID || len(grupos["término"].Opciones) != 1 {
		t.Errorf("el grupo Término del destino se usa tal cual: %+v", grupos)
	}
	nuevo := grupos["Adicionales"]
	if nuevo.SucursalID != destino.ID || nuevo.Maximo != 2 || len(nuevo.Opciones) != 1 ||
		nuevo.Opciones[0].Precio.String() != "3.00" || nuevo.Opciones[0].InsumoID == nil || *nuevo.Opciones[0].InsumoID != queso.ID {
		t.Errorf("grupo Adicionales copiado: %+v", nuevo)
	}
	if asignados, _ := catalogo.Insumos.Asignados(ctx, destino.ID, []int64{queso.ID}); !asignados[queso.ID] {
		t.Error("el insumo de la opción queda asignado al destino")
	}

	menuCopia, err := model.Query[models.Producto]().WhereEq("sucursal_id", destino.ID).WhereEq("nombre", "Menú ejecutivo").
		WithQuery("componentes", func(q *model.Builder[models.ComboComponente]) *model.Builder[models.ComboComponente] {
			return q.OrderBy("orden").OrderBy("id").With("producto")
		}).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !menuCopia.EsCombo() || *menuCopia.Dias != "1,2,3,4,5" || *menuCopia.HoraDesde != "12:00" || *menuCopia.HoraHasta != "16:00" ||
		menuCopia.PrecioDelivery.String() != "22.00" || len(menuCopia.Componentes) != 3 {
		t.Fatalf("combo copiado: %+v", menuCopia)
	}
	for _, c := range menuCopia.Componentes {
		if c.Producto.SucursalID != destino.ID {
			t.Errorf("el plato %s del combo es de otra sucursal", c.Producto.Nombre)
		}
	}
	if c := menuCopia.Componentes[1]; c.Grupo != "Entrada" || c.ProductoID != propios.ID || c.Extra.String() != "2.00" {
		t.Errorf("los tequeños del combo son los del destino: %+v", c)
	}
	if c := menuCopia.Componentes[2]; c.Grupo != "Fondo" || c.Orden != 1 || c.ProductoID != lomoCopia.ID {
		t.Errorf("el fondo del combo es el lomo copiado: %+v", c)
	}

	// Copiar otra vez no duplica grupos ni combos.
	client.ActingAs(&admin).PostJSON(ruta, map[string]any{"origen_id": origen.ID}).AssertCreated().
		AssertJSONPath("data.modificadores", 0).AssertJSONPath("data.combos", 0).AssertJSONPath("data.omitidos", 4)
	client.AssertDatabaseCount("combo_componentes", 6)
}

func TestFoodCostDeUnComboSumaLaRecetaDeSusPlatos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "foodcost.list", "producto.list")
	sucursal := client.Create(factories.Sucursal)
	fondos := crearCategoria(t, client, sucursal.ID, "Fondos")
	papa := insumoConCosto(t, client, "Papa", "kg", "3")
	queso := insumoConCosto(t, client, "Queso", "kg", "25")
	lomoFino := insumoConCosto(t, client, "Lomo fino", "kg", "45")
	chicha := insumoConCosto(t, client, "Chicha", "l", "4")
	causa := platoConPrecio(t, client, fondos.ID, "Causa", "12", lleva(papa, "1"))             // 3.00
	tequenos := platoConPrecio(t, client, fondos.ID, "Tequeños", "14", lleva(queso, "0.2"))    // 5.00
	lomo := platoConPrecio(t, client, fondos.ID, "Lomo saltado", "35", lleva(lomoFino, "0.2")) // 9.00
	// 35.40 con IGV del 18% son 30 sin IGV; su receta propia es un vaso de chicha (1.00).
	menu := platoConPrecio(t, client, fondos.ID, "Menú", "35.40", lleva(chicha, "0.25"))
	actualizar(t, client, "productos", menu.ID, db.Values{"tipo": models.ProductoCombo})
	for _, c := range []models.ComboComponente{
		{ComboID: menu.ID, Grupo: "Entrada", ProductoID: causa.ID},
		{ComboID: menu.ID, Grupo: "Entrada", ProductoID: tequenos.ID},
		{ComboID: menu.ID, Grupo: "Fondo", Orden: 1, ProductoID: lomo.ID},
	} {
		crear(t, client, &c)
	}
	api := client.ActingAs(&admin)
	base := "/sucursales/" + itoa(sucursal.ID)

	// Chicha 1 + la entrada más cara (tequeños, 5) + lomo 9 = 15; 15 / 30 = 50%.
	api.GetJSON("/api"+base+"/costo-por-plato/"+itoa(menu.ID)).AssertOK().
		AssertJSONPath("data.costo", "15.00").
		AssertJSONPath("data.food_cost", "50.00").
		AssertJSONPath("data.componentes.0.grupo", "Entrada").
		AssertJSONPath("data.componentes.0.plato", "Tequeños").
		AssertJSONPath("data.componentes.0.opciones", 2).
		AssertJSONPath("data.componentes.0.costo", "5.00").
		AssertJSONPath("data.componentes.1.plato", "Lomo saltado")
	api.Get(base+"/productos").AssertOK().AssertProp("costos."+itoa(menu.ID)+".costo", "15.00")

	// Sin los tequeños a la venta, la entrada que cuenta es la causa.
	actualizar(t, client, "productos", tequenos.ID, db.Values{"activo": false})
	api.GetJSON("/api"+base+"/costo-por-plato/"+itoa(menu.ID)).AssertOK().
		AssertJSONPath("data.costo", "13.00").AssertJSONPath("data.componentes.0.plato", "Causa")

	// Un combo sin receta propia se costea con la de sus platos.
	if _, err := db.Table("recetas").WhereEq("producto_id", menu.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	api.GetJSON("/api"+base+"/costo-por-plato/"+itoa(menu.ID)).AssertOK().
		AssertJSONPath("data.costo", "12.00").AssertJSONPath("data.sin_receta", false)
}
