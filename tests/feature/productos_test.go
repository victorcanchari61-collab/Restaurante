package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func crearCategoria(t *testing.T, client *laraveltest.Client, sucursalID int64, nombre string) models.Categoria {
	t.Helper()
	categoria := models.Categoria{SucursalID: sucursalID, Nombre: nombre, Activo: true}
	if err := model.Create(client.Context(), &categoria); err != nil {
		t.Fatal(err)
	}

	return categoria
}

func crearEstacion(t *testing.T, client *laraveltest.Client, sucursalID int64, nombre string) models.Estacion {
	t.Helper()
	estacion := models.Estacion{SucursalID: sucursalID, Nombre: nombre, Activo: true}
	if err := model.Create(client.Context(), &estacion); err != nil {
		t.Fatal(err)
	}

	return estacion
}

// crearProducto crea un plato de S/ 25 en la categoría, en la carta de la sucursal de la categoría.
func crearProducto(t *testing.T, client *laraveltest.Client, categoriaID int64, nombre string) models.Producto {
	t.Helper()
	categoria, err := model.Find[models.Categoria](client.Context(), categoriaID)
	if err != nil {
		t.Fatal(err)
	}
	producto := models.Producto{
		SucursalID: categoria.SucursalID, CategoriaID: categoriaID, Nombre: nombre,
		Precio: numeric.MustParse("25.00"), Activo: true,
	}
	if err := model.Create(client.Context(), &producto); err != nil {
		t.Fatal(err)
	}

	return producto
}

func TestEstacionesSeGestionanPorSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "estacion.list", "estacion.create", "estacion.edit", "estacion.delete")
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	parrilla := crearEstacion(t, client, sucursal.ID, "Parrilla")
	crearEstacion(t, client, otra.ID, "Horno")
	ruta := "/sucursales/" + itoa(sucursal.ID) + "/estaciones"
	web := client.ActingAs(&admin)

	web.From("/dashboard").PutJSON("/sucursal-activa", map[string]any{"sucursal_id": sucursal.ID})
	web.Get("/estaciones").AssertRedirect(ruta)
	web.Get(ruta).AssertOK().AssertInertia("Estaciones/Index").
		AssertSee("Parrilla").AssertDontSee("Horno")

	web.Post(ruta, url.Values{"nombre": {"Parrilla"}}).
		AssertInvalidMessage("nombre", "Ya existe una estación con ese nombre en esta sucursal.")
	web.Post(ruta, url.Values{"nombre": {"Horno"}, "activo": {"true"}}).AssertRedirect(ruta)
	client.AssertDatabaseHas("estaciones", db.Values{"sucursal_id": sucursal.ID, "nombre": "Horno", "activo": true})

	web.Put("/estaciones/"+itoa(parrilla.ID), url.Values{"nombre": {"Parrilla"}, "activo": {"false"}}).
		AssertRedirect(ruta)
	client.AssertDatabaseHas("estaciones", db.Values{"id": parrilla.ID, "activo": false})
}

func TestEliminarEstacionDejaSusProductosSinEstacion(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "estacion.delete")
	sucursal := client.Create(factories.Sucursal)
	bar := crearEstacion(t, client, sucursal.ID, "Bar")
	producto := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Bebidas").ID, "Pisco sour")
	if err := model.Update(client.Context(), &producto, db.Values{"estacion_id": bar.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Delete("/estaciones/" + itoa(bar.ID)).AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/estaciones")
	client.AssertDatabaseHas("productos", db.Values{"id": producto.ID, "estacion_id": nil})
}

func TestProductosRequierenPermiso(t *testing.T) {
	client := tests.New(t)
	cocinero := userWithRole(t, client, models.RoleCocinero)
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&cocinero).Get("/productos").AssertForbidden()
	client.ActingAs(&cocinero).Get("/sucursales/" + itoa(sucursal.ID) + "/productos").AssertForbidden()
	client.ActingAs(&cocinero).Get("/estaciones").AssertForbidden()
	client.ActingAs(&cocinero).Post("/sucursales/"+itoa(sucursal.ID)+"/categorias", url.Values{"nombre": {"Fondos"}}).AssertForbidden()
	client.AssertDatabaseCount("categorias", 0)
}

func TestProductosSeCreanEditanYEliminan(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.list", "producto.create", "producto.edit", "producto.delete")
	sucursal := client.Create(factories.Sucursal)
	fondos := crearCategoria(t, client, sucursal.ID, "Fondos")
	cocina := crearEstacion(t, client, sucursal.ID, "Cocina caliente")
	crearProducto(t, client, fondos.ID, "Ají de gallina")
	ruta := "/sucursales/" + itoa(sucursal.ID) + "/productos"

	client.ActingAs(&admin).Get("/productos").AssertRedirect(ruta)
	client.ActingAs(&admin).Get(ruta).AssertOK().AssertInertia("Productos/Index").AssertSee("Ají de gallina")

	client.ActingAs(&admin).PostJSON(ruta, map[string]any{"categoria_id": 999, "estacion_id": 999, "precio": "-1", "nombre": "Ají de gallina"}).
		AssertInvalidMessage("categoria_id", "Elige una categoría de esta sucursal.").
		AssertInvalidMessage("estacion_id", "Elige una estación de esta sucursal.").
		AssertInvalidMessage("nombre", "Ya existe un producto con ese nombre en esta sucursal.").
		AssertInvalid("precio")

	client.ActingAs(&admin).PostJSON(ruta, map[string]any{
		"categoria_id": fondos.ID, "estacion_id": cocina.ID, "nombre": "Lomo saltado", "precio": "38.50", "activo": true,
	}).AssertRedirect(ruta)
	lomo, err := model.Query[models.Producto]().WhereEq("nombre", "Lomo saltado").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if lomo.SucursalID != sucursal.ID || lomo.EstacionID == nil || *lomo.EstacionID != cocina.ID || lomo.Precio.String() != "38.50" {
		t.Fatalf("producto guardado mal: %+v", lomo)
	}

	client.ActingAs(&admin).PutJSON("/productos/"+itoa(lomo.ID), map[string]any{
		"categoria_id": fondos.ID, "estacion_id": nil, "nombre": "Lomo saltado", "precio": "40.00", "activo": false,
	}).AssertRedirect(ruta)
	client.AssertDatabaseHas("productos", db.Values{"id": lomo.ID, "estacion_id": nil, "precio": "40.00", "activo": false})

	client.ActingAs(&admin).Delete("/productos/" + itoa(lomo.ID)).AssertRedirect(ruta)
	client.AssertDatabaseMissing("productos", db.Values{"id": lomo.ID})
}

func TestCategoriaConProductosNoSeElimina(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "categoria.create", "categoria.delete")
	sucursal := client.Create(factories.Sucursal)
	bebidas := crearCategoria(t, client, sucursal.ID, "Bebidas")
	postres := crearCategoria(t, client, sucursal.ID, "Postres")
	crearProducto(t, client, bebidas.ID, "Chicha morada")
	ruta := "/sucursales/" + itoa(sucursal.ID) + "/productos"

	client.ActingAs(&admin).Post("/sucursales/"+itoa(sucursal.ID)+"/categorias", url.Values{"nombre": {"Bebidas"}}).
		AssertInvalidMessage("nombre", "Ya existe una categoría con ese nombre en esta sucursal.")

	client.ActingAs(&admin).DeleteJSON("/categorias/"+itoa(bebidas.ID)).
		AssertInvalidMessage("categoria", "No puedes eliminar una categoría que tiene productos.")
	client.AssertDatabaseHas("categorias", db.Values{"id": bebidas.ID})

	client.ActingAs(&admin).Delete("/categorias/" + itoa(postres.ID)).AssertRedirect(ruta)
	client.AssertDatabaseMissing("categorias", db.Values{"id": postres.ID})
}

func TestAPIDeLaCarta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"producto.list", "producto.create", "producto.edit", "producto.delete",
		"categoria.create", "categoria.edit", "categoria.delete",
		"estacion.list", "estacion.create", "estacion.edit", "estacion.delete")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	s := "/api/sucursales/" + itoa(sucursal.ID)

	api.PostJSON(s+"/estaciones", map[string]any{"nombre": "Bar", "activo": true}).AssertCreated().
		AssertJSONPath("data.nombre", "Bar").AssertJSONPath("data.sucursal_id", sucursal.ID)
	api.PostJSON(s+"/categorias", map[string]any{"nombre": "Bebidas", "orden": 1, "activo": true}).AssertCreated()
	bar, err := model.Query[models.Estacion]().WhereEq("nombre", "Bar").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	bebidas, err := model.Query[models.Categoria]().WhereEq("nombre", "Bebidas").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	api.PostJSON(s+"/productos", map[string]any{
		"categoria_id": bebidas.ID, "estacion_id": bar.ID, "nombre": "Pisco sour", "precio": "22.00", "activo": true,
	}).AssertCreated().AssertJSONPath("data.precio", "22.00").AssertJSONPath("data.sucursal_id", sucursal.ID)
	pisco, err := model.Query[models.Producto]().WhereEq("nombre", "Pisco sour").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	api.GetJSON(s+"/productos").AssertOK().
		AssertJSONPath("data.0.categoria.nombre", "Bebidas").
		AssertJSONPath("data.0.estacion.nombre", "Bar")
	api.GetJSON(s+"/categorias").AssertOK().AssertJSONPath("data.0.productos.0.nombre", "Pisco sour")
	api.GetJSON(s+"/estaciones").AssertOK().AssertJSONPath("data.0.productos_count", 1)
	api.GetJSON("/api/productos/"+itoa(pisco.ID)).AssertOK().AssertJSONPath("data.nombre", "Pisco sour")

	api.PutJSON("/api/productos/"+itoa(pisco.ID), map[string]any{
		"categoria_id": bebidas.ID, "nombre": "Pisco sour catedral", "precio": "28.00", "activo": true,
	}).AssertOK().AssertJSONPath("data.estacion_id", nil)

	api.DeleteJSON("/api/categorias/" + itoa(bebidas.ID)).AssertUnprocessable()
	api.DeleteJSON("/api/productos/" + itoa(pisco.ID)).AssertNoContent()
	api.DeleteJSON("/api/categorias/" + itoa(bebidas.ID)).AssertNoContent()
	api.DeleteJSON("/api/estaciones/" + itoa(bar.ID)).AssertNoContent()
}
