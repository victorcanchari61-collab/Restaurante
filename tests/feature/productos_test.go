package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

func crearCategoria(t *testing.T, client *laraveltest.Client, nombre string) models.Categoria {
	t.Helper()
	categoria := models.Categoria{Nombre: nombre, Activo: true}
	if err := model.Create(client.Context(), &categoria); err != nil {
		t.Fatal(err)
	}

	return categoria
}

func crearEstacion(t *testing.T, client *laraveltest.Client, nombre string) models.Estacion {
	t.Helper()
	estacion := models.Estacion{Nombre: nombre, Activo: true}
	if err := model.Create(client.Context(), &estacion); err != nil {
		t.Fatal(err)
	}

	return estacion
}

func crearProducto(t *testing.T, client *laraveltest.Client, categoriaID int64, nombre string) models.Producto {
	t.Helper()
	producto := models.Producto{CategoriaID: categoriaID, Nombre: nombre, Precio: numeric.MustParse("25.00"), Activo: true}
	if err := model.Create(client.Context(), &producto); err != nil {
		t.Fatal(err)
	}

	return producto
}

func TestEstacionesSeGestionan(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "estacion.list", "estacion.create", "estacion.edit", "estacion.delete")
	parrilla := crearEstacion(t, client, "Parrilla")

	client.ActingAs(&admin).Get("/estaciones").AssertOK().AssertInertia("Estaciones/Index").AssertSee("Parrilla")

	client.ActingAs(&admin).Post("/estaciones", url.Values{"nombre": {"Parrilla"}}).
		AssertInvalidMessage("nombre", "Ya existe una estación con ese nombre.")
	client.ActingAs(&admin).Post("/estaciones", url.Values{"nombre": {"Bar"}, "activo": {"true"}}).AssertRedirect("/estaciones")
	client.AssertDatabaseHas("estaciones", db.Values{"nombre": "Bar", "activo": true})

	client.ActingAs(&admin).Put("/estaciones/"+itoa(parrilla.ID), url.Values{"nombre": {"Parrilla"}, "activo": {"false"}}).
		AssertRedirect("/estaciones")
	client.AssertDatabaseHas("estaciones", db.Values{"id": parrilla.ID, "activo": false})
}

func TestEliminarEstacionDejaSusProductosSinEstacion(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "estacion.delete")
	bar := crearEstacion(t, client, "Bar")
	producto := crearProducto(t, client, crearCategoria(t, client, "Bebidas").ID, "Pisco sour")
	if err := model.Update(client.Context(), &producto, db.Values{"estacion_id": bar.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Delete("/estaciones/" + itoa(bar.ID)).AssertRedirect("/estaciones")
	client.AssertDatabaseHas("productos", db.Values{"id": producto.ID, "estacion_id": nil})
}

func TestProductosRequierenPermiso(t *testing.T) {
	client := tests.New(t)
	cocinero := userWithRole(t, client, models.RoleCocinero)

	client.ActingAs(&cocinero).Get("/productos").AssertForbidden()
	client.ActingAs(&cocinero).Get("/estaciones").AssertForbidden()
	client.ActingAs(&cocinero).Post("/categorias", url.Values{"nombre": {"Fondos"}}).AssertForbidden()
	client.AssertDatabaseCount("categorias", 0)
}

func TestProductosSeCreanEditanYEliminan(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.list", "producto.create", "producto.edit", "producto.delete")
	fondos := crearCategoria(t, client, "Fondos")
	cocina := crearEstacion(t, client, "Cocina caliente")
	crearProducto(t, client, fondos.ID, "Ají de gallina")

	client.ActingAs(&admin).Get("/productos").AssertOK().AssertInertia("Productos/Index").AssertSee("Ají de gallina")

	client.ActingAs(&admin).PostJSON("/productos", map[string]any{"categoria_id": 999, "estacion_id": 999, "precio": "-1", "nombre": "Ají de gallina"}).
		AssertInvalidMessage("categoria_id", "La categoría elegida no existe.").
		AssertInvalidMessage("estacion_id", "La estación elegida no existe.").
		AssertInvalidMessage("nombre", "Ya existe un producto con ese nombre.").
		AssertInvalid("precio")

	client.ActingAs(&admin).PostJSON("/productos", map[string]any{
		"categoria_id": fondos.ID, "estacion_id": cocina.ID, "nombre": "Lomo saltado", "precio": "38.50", "activo": true,
	}).AssertRedirect("/productos")
	lomo, err := model.Query[models.Producto]().WhereEq("nombre", "Lomo saltado").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if lomo.EstacionID == nil || *lomo.EstacionID != cocina.ID || lomo.Precio.String() != "38.50" {
		t.Fatalf("producto guardado mal: %+v", lomo)
	}

	client.ActingAs(&admin).PutJSON("/productos/"+itoa(lomo.ID), map[string]any{
		"categoria_id": fondos.ID, "estacion_id": nil, "nombre": "Lomo saltado", "precio": "40.00", "activo": false,
	}).AssertRedirect("/productos")
	client.AssertDatabaseHas("productos", db.Values{"id": lomo.ID, "estacion_id": nil, "precio": "40.00", "activo": false})

	client.ActingAs(&admin).Delete("/productos/" + itoa(lomo.ID)).AssertRedirect("/productos")
	client.AssertDatabaseMissing("productos", db.Values{"id": lomo.ID})
}

func TestCategoriaConProductosNoSeElimina(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "categoria.create", "categoria.delete")
	bebidas := crearCategoria(t, client, "Bebidas")
	postres := crearCategoria(t, client, "Postres")
	crearProducto(t, client, bebidas.ID, "Chicha morada")

	client.ActingAs(&admin).Post("/categorias", url.Values{"nombre": {"Bebidas"}}).
		AssertInvalidMessage("nombre", "Ya existe una categoría con ese nombre.")

	client.ActingAs(&admin).DeleteJSON("/categorias/"+itoa(bebidas.ID)).
		AssertInvalidMessage("categoria", "No puedes eliminar una categoría que tiene productos.")
	client.AssertDatabaseHas("categorias", db.Values{"id": bebidas.ID})

	client.ActingAs(&admin).Delete("/categorias/" + itoa(postres.ID)).AssertRedirect("/productos")
	client.AssertDatabaseMissing("categorias", db.Values{"id": postres.ID})
}

func TestAPIDeLaCarta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"producto.list", "producto.create", "producto.edit", "producto.delete",
		"categoria.create", "categoria.edit", "categoria.delete",
		"estacion.list", "estacion.create", "estacion.edit", "estacion.delete")
	api := client.ActingAs(&admin)

	api.PostJSON("/api/estaciones", map[string]any{"nombre": "Bar", "activo": true}).AssertCreated().AssertJSONPath("data.nombre", "Bar")
	api.PostJSON("/api/categorias", map[string]any{"nombre": "Bebidas", "orden": 1, "activo": true}).AssertCreated()
	bar, err := model.Query[models.Estacion]().WhereEq("nombre", "Bar").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	bebidas, err := model.Query[models.Categoria]().WhereEq("nombre", "Bebidas").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	api.PostJSON("/api/productos", map[string]any{
		"categoria_id": bebidas.ID, "estacion_id": bar.ID, "nombre": "Pisco sour", "precio": "22.00", "activo": true,
	}).AssertCreated().AssertJSONPath("data.precio", "22.00")
	pisco, err := model.Query[models.Producto]().WhereEq("nombre", "Pisco sour").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	api.GetJSON("/api/productos").AssertOK().
		AssertJSONPath("data.0.categoria.nombre", "Bebidas").
		AssertJSONPath("data.0.estacion.nombre", "Bar")
	api.GetJSON("/api/categorias").AssertOK().AssertJSONPath("data.0.productos.0.nombre", "Pisco sour")
	api.GetJSON("/api/estaciones").AssertOK().AssertJSONPath("data.0.productos_count", 1)

	api.PutJSON("/api/productos/"+itoa(pisco.ID), map[string]any{
		"categoria_id": bebidas.ID, "nombre": "Pisco sour catedral", "precio": "28.00", "activo": true,
	}).AssertOK().AssertJSONPath("data.estacion_id", nil)

	api.DeleteJSON("/api/categorias/" + itoa(bebidas.ID)).AssertUnprocessable()
	api.DeleteJSON("/api/productos/" + itoa(pisco.ID)).AssertNoContent()
	api.DeleteJSON("/api/categorias/" + itoa(bebidas.ID)).AssertNoContent()
	api.DeleteJSON("/api/estaciones/" + itoa(bar.ID)).AssertNoContent()
}
