package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// dosCartas arma una marisquería y una pollería, cada una con su carta.
type dosCartas struct {
	mar, pollo       models.Sucursal
	mariscos, pollos models.Categoria
	fria, horno      models.Estacion
	ceviche, brasa   models.Producto
}

func nuevasCartas(t *testing.T, client *laraveltest.Client) dosCartas {
	t.Helper()
	c := dosCartas{mar: client.Create(factories.Sucursal), pollo: client.Create(factories.Sucursal)}
	c.mariscos = crearCategoria(t, client, c.mar.ID, "Mariscos")
	c.pollos = crearCategoria(t, client, c.pollo.ID, "Pollos")
	c.fria = crearEstacion(t, client, c.mar.ID, "Cocina fría")
	c.horno = crearEstacion(t, client, c.pollo.ID, "Horno")
	c.ceviche = crearProducto(t, client, c.mariscos.ID, "Ceviche")
	c.brasa = crearProducto(t, client, c.pollos.ID, "Pollo a la brasa")

	return c
}

func TestCadaSucursalTieneSuCarta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.list", "producto.create", "estacion.list")
	c := nuevasCartas(t, client)
	mar := "/sucursales/" + itoa(c.mar.ID)
	web := client.ActingAs(&admin)

	web.Get(mar + "/productos").AssertOK().AssertSee("Ceviche").AssertDontSee("Pollo a la brasa")
	web.Get(mar + "/estaciones").AssertOK().AssertSee("Cocina fría").AssertDontSee("Horno")
	web.GetJSON("/api/sucursales/"+itoa(c.pollo.ID)+"/productos").AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.nombre", "Pollo a la brasa")
	web.GetJSON("/api/sucursales/"+itoa(c.pollo.ID)+"/categorias").AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.nombre", "Pollos")

	// Un producto no usa la categoría ni la estación de otra sucursal; el nombre sí se repite entre sucursales.
	web.PostJSON(mar+"/productos", map[string]any{
		"categoria_id": c.pollos.ID, "estacion_id": c.horno.ID, "nombre": "Pollo a la brasa", "precio": "50",
	}).AssertUnprocessable().
		AssertInvalidMessage("categoria_id", "Elige una categoría de esta sucursal.").
		AssertInvalidMessage("estacion_id", "Elige una estación de esta sucursal.").
		AssertValid("nombre")
	web.PostJSON(mar+"/productos", map[string]any{
		"categoria_id": c.mariscos.ID, "estacion_id": c.fria.ID, "nombre": "Pollo a la brasa", "precio": "50", "activo": true,
	}).AssertRedirect(mar + "/productos")
	client.AssertDatabaseCount("productos", 3)
}

func TestUsuarioDeUnaSucursalNoVeNiTocaLaCartaDeOtra(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, models.RoleAdmin,
		"producto.list", "producto.create", "producto.edit", "producto.delete",
		"categoria.create", "categoria.edit", "categoria.delete",
		"estacion.list", "estacion.create", "estacion.edit", "estacion.delete")
	c := nuevasCartas(t, client)
	asignarSucursal(t, client, &user, c.mar.ID)
	pollo := "/sucursales/" + itoa(c.pollo.ID)
	web := client.ActingAs(&user)

	web.Get("/productos").AssertRedirect("/sucursales/" + itoa(c.mar.ID) + "/productos")
	web.Get(pollo + "/productos").AssertNotFound()
	web.Get(pollo + "/estaciones").AssertNotFound()
	web.PostJSON(pollo+"/categorias", map[string]any{"nombre": "Postres"}).AssertNotFound()
	web.GetJSON("/api" + pollo + "/categorias").AssertNotFound()
	web.GetJSON("/api/productos/" + itoa(c.brasa.ID)).AssertNotFound()
	web.PutJSON("/productos/"+itoa(c.brasa.ID), map[string]any{
		"categoria_id": c.pollos.ID, "nombre": "Pollo", "precio": "1", "activo": true,
	}).AssertNotFound()
	web.PutJSON("/productos/"+itoa(c.brasa.ID)+"/receta", map[string]any{"insumos": []any{}}).AssertNotFound()
	web.Delete("/productos/" + itoa(c.brasa.ID)).AssertNotFound()
	web.Delete("/categorias/" + itoa(c.pollos.ID)).AssertNotFound()
	web.PutJSON("/estaciones/"+itoa(c.horno.ID), map[string]any{"nombre": "Horno 2"}).AssertNotFound()
	client.AssertDatabaseHas("productos", db.Values{"id": c.brasa.ID, "nombre": "Pollo a la brasa"})
	client.AssertDatabaseCount("categorias", 2)
}

func TestPedidoNoAceptaPlatosDeOtraSucursal(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	c := nuevasCartas(t, client)
	mesa := crearMesa(t, client, crearArea(t, client, c.mar.ID, "Salón").ID, "1")
	api := client.ActingAs(&mesero)

	api.PostJSON("/api/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertCreated()
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	res := api.Get("/pedidos/" + itoa(pedido.ID)).AssertOK().AssertSee("Ceviche").AssertDontSee("Pollo a la brasa")
	if carta := res.Prop[[]map[string]any]("carta"); len(carta) != 1 {
		t.Errorf("la carta del pedido debe ser solo la de su sucursal: %v", carta)
	}

	envios := "/api/pedidos/" + itoa(pedido.ID) + "/envios"
	api.PostJSON(envios, map[string]any{"items": []map[string]any{{"producto_id": c.brasa.ID, "cantidad": 1}}}).
		AssertInvalid("items.0.producto_id")
	client.AssertDatabaseCount("pedido_items", 0)
	api.PostJSON(envios, map[string]any{"items": []map[string]any{{"producto_id": c.ceviche.ID, "cantidad": 1}}}).
		AssertCreated()
}

func TestCartaQRSoloMuestraYAceptaLosPlatosDeSuSucursal(t *testing.T) {
	client := tests.New(t)
	s := nuevoSalonQR(t, client)
	otra := client.Create(factories.Sucursal)
	brasa := crearProducto(t, client, crearCategoria(t, client, otra.ID, "Pollos").ID, "Pollo a la brasa")

	client.Get(s.carta()).AssertOK().AssertSee("Lomo saltado").AssertDontSee("Pollo a la brasa").AssertDontSee("Pollos")

	client.PostJSON(s.carta()+"/pedidos", s.pedido(plato(brasa, 1))).
		AssertInvalidMessage("items.0.producto_id", "Este plato ya no está disponible.")
	client.AssertDatabaseCount("pedidos_qr", 0)
}

func TestPromocionDeUnPlatoEsDeLaSucursalDeSuCarta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "promocion.create")
	c := nuevasCartas(t, client)
	api := client.ActingAs(&admin)
	promo := func(extra map[string]any) map[string]any {
		p := map[string]any{"nombre": "Martes", "porcentaje": "10", "activo": true}
		for k, v := range extra {
			p[k] = v
		}
		return p
	}

	api.PostJSON("/api/promociones", promo(map[string]any{"alcance": "producto", "producto_id": c.brasa.ID})).
		AssertInvalidMessage("sucursal_id", "Elige la sucursal de la carta a la que aplica.")
	api.PostJSON("/api/promociones", promo(map[string]any{"alcance": "producto", "producto_id": c.brasa.ID, "sucursal_id": c.mar.ID})).
		AssertInvalidMessage("producto_id", "Ese producto no es de la carta de la sucursal elegida.")
	api.PostJSON("/api/promociones", promo(map[string]any{"alcance": "categoria", "categoria_id": c.pollos.ID, "sucursal_id": c.mar.ID})).
		AssertInvalidMessage("categoria_id", "Esa categoría no es de la carta de la sucursal elegida.")
	client.AssertDatabaseCount("promociones", 0)

	api.PostJSON("/api/promociones", promo(map[string]any{"alcance": "producto", "producto_id": c.brasa.ID, "sucursal_id": c.pollo.ID})).
		AssertCreated()
	api.PostJSON("/api/promociones", promo(map[string]any{"alcance": "todo"})).AssertCreated()
}

func TestCocinaMuestraSoloLasEstacionesDeSuSucursal(t *testing.T) {
	client := tests.New(t)
	cocinero := userWithRole(t, client, models.RoleCocinero, "cocina.list")
	c := nuevasCartas(t, client)

	res := client.ActingAs(&cocinero).Get("/sucursales/" + itoa(c.mar.ID) + "/cocina").AssertOK().
		AssertSee("Cocina fría").AssertDontSee("Horno")
	if estaciones := res.Prop[[]map[string]any]("estaciones"); len(estaciones) != 1 {
		t.Errorf("la cocina debe ver solo sus estaciones: %v", estaciones)
	}
}

func TestCopiarCartaDeOtraSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.list", "producto.copiar")
	c := nuevasCartas(t, client)
	ctx := client.Context()
	if err := model.Update(ctx, &c.brasa, db.Values{"estacion_id": c.horno.ID, "precio": "59.90"}); err != nil {
		t.Fatal(err)
	}
	pollo := insumoConCosto(t, client, "Pollo entero", "und", "18")
	papa := insumoConCosto(t, client, "Papa", "kg", "2")
	receta := []models.Receta{lleva(pollo, "0.25"), lleva(papa, "0.3")}
	for i := range receta {
		receta[i].ProductoID = c.brasa.ID
	}
	if err := model.CreateMany(ctx, receta); err != nil {
		t.Fatal(err)
	}
	// La marisquería ya tiene su chicha: no se duplica.
	crearProducto(t, client, crearCategoria(t, client, c.pollo.ID, "Bebidas").ID, "Chicha morada")
	crearProducto(t, client, crearCategoria(t, client, c.mar.ID, "bebidas").ID, "Chicha Morada")
	mar := "/sucursales/" + itoa(c.mar.ID)
	api := client.ActingAs(&admin)

	api.PostJSON("/api"+mar+"/carta-copia", map[string]any{"origen_id": c.mar.ID}).
		AssertInvalidMessage("origen_id", "Elige otra sucursal: esta es la que recibe la carta.")

	api.PostJSON("/api"+mar+"/carta-copia", map[string]any{"origen_id": c.pollo.ID}).AssertCreated().
		AssertJSONPath("data.productos", 1).
		AssertJSONPath("data.categorias", 1).
		AssertJSONPath("data.estaciones", 1).
		AssertJSONPath("data.recetas", 1).
		AssertJSONPath("data.omitidos", 1)

	copia, err := model.Query[models.Producto]().WhereEq("sucursal_id", c.mar.ID).WhereEq("nombre", "Pollo a la brasa").
		With("categoria", "estacion", "recetas").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if copia.Precio.String() != "59.90" || copia.Categoria.SucursalID != c.mar.ID || copia.Categoria.Nombre != "Pollos" ||
		copia.Estacion == nil || copia.Estacion.SucursalID != c.mar.ID || copia.Estacion.Nombre != "Horno" || len(copia.Recetas) != 2 {
		t.Fatalf("la copia debe quedar en la carta de la marisquería: %+v", copia)
	}
	client.AssertDatabaseCount("productos", 5)
	client.AssertDatabaseCount("categorias", 5)
	client.AssertDatabaseCount("recetas", 4)
	// La marisquería no usaba esos insumos: con las recetas copiadas quedan asignados.
	for _, insumo := range []models.Insumo{pollo, papa} {
		client.AssertDatabaseHas("insumo_sucursal", db.Values{"insumo_id": insumo.ID, "sucursal_id": c.mar.ID})
	}

	// Copiar otra vez no duplica nada.
	api.PostJSON("/api"+mar+"/carta-copia", map[string]any{"origen_id": c.pollo.ID}).AssertCreated().
		AssertJSONPath("data.productos", 0).AssertJSONPath("data.categorias", 0).AssertJSONPath("data.omitidos", 2)
	client.AssertDatabaseCount("productos", 5)

	api.From(mar+"/productos").Post(mar+"/carta-copia", url.Values{"origen_id": {itoa(c.pollo.ID)}}).
		AssertRedirect(mar + "/productos")
}

func TestCopiarCartaPideSuPermisoYUnaSucursalPropia(t *testing.T) {
	client := tests.New(t)
	sinPermiso := userWithRole(t, client, models.RoleMesero, "producto.list")
	fijo := userWithRole(t, client, models.RoleAdmin, "producto.copiar")
	c := nuevasCartas(t, client)
	asignarSucursal(t, client, &fijo, c.mar.ID)
	ruta := "/api/sucursales/" + itoa(c.mar.ID) + "/carta-copia"

	client.ActingAs(&sinPermiso).PostJSON(ruta, map[string]any{"origen_id": c.pollo.ID}).AssertForbidden()
	client.ActingAs(&fijo).PostJSON(ruta, map[string]any{"origen_id": c.pollo.ID}).
		AssertInvalidMessage("origen_id", "No puedes copiar la carta de esa sucursal.")
	client.ActingAs(&fijo).PostJSON("/api/sucursales/"+itoa(c.pollo.ID)+"/carta-copia", map[string]any{"origen_id": c.mar.ID}).
		AssertNotFound()
	client.AssertDatabaseCount("productos", 2)
}

func TestSucursalConCartaNoSeElimina(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "sucursal.delete")
	c := nuevasCartas(t, client)

	client.ActingAs(&admin).DeleteJSON("/api/sucursales/" + itoa(c.mar.ID)).AssertInvalid("sucursal")
	client.AssertDatabaseHas("sucursales", db.Values{"id": c.mar.ID})
}

func TestLaSucursalElegidaEsLaDeLaPaginaAbierta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.list")
	c := nuevasCartas(t, client)
	web := client.ActingAs(&admin)

	web.PutJSON("/sucursal-activa", map[string]any{"sucursal_id": c.mar.ID})
	web.Get("/sucursales/"+itoa(c.pollo.ID)+"/productos").AssertOK().AssertProp("sucursal_activa", c.pollo.ID)
	web.Get("/productos").AssertRedirect("/sucursales/" + itoa(c.pollo.ID) + "/productos")
}
