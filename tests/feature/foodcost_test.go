package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func insumoConCosto(t *testing.T, client *laraveltest.Client, nombre, unidad, costo string) models.Insumo {
	t.Helper()
	insumo := models.Insumo{Nombre: nombre, Categoria: "cocina", Unidad: unidad, Costo: numeric.MustParse(costo), Activo: true}
	if err := model.Create(client.Context(), &insumo); err != nil {
		t.Fatal(err)
	}

	return insumo
}

func platoConPrecio(t *testing.T, client *laraveltest.Client, categoriaID int64, nombre, precio string,
	receta ...models.Receta) models.Producto {
	t.Helper()
	producto := models.Producto{CategoriaID: categoriaID, Nombre: nombre, Precio: numeric.MustParse(precio), Activo: true}
	if err := model.Create(client.Context(), &producto); err != nil {
		t.Fatal(err)
	}
	for i := range receta {
		receta[i].ProductoID = producto.ID
	}
	if len(receta) > 0 {
		if err := model.CreateMany(client.Context(), receta); err != nil {
			t.Fatal(err)
		}
	}

	return producto
}

func lleva(insumo models.Insumo, cantidad string) models.Receta {
	return models.Receta{InsumoID: insumo.ID, Cantidad: numeric.MustParse(cantidad)}
}

func TestCostoPorPlatoSaleDeLaRecetaYDelPrecioSinIGV(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "foodcost.list", "foodcost.edit", "producto.list")
	sucursal := client.Create(factories.Sucursal)
	fondos := crearCategoria(t, client, "Fondos")
	lomoFino := insumoConCosto(t, client, "Lomo fino", "kg", "45")
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4.5")
	lechuga := insumoConCosto(t, client, "Lechuga", "und", "0")
	lomo := platoConPrecio(t, client, fondos.ID, "Lomo saltado", "29.50", lleva(lomoFino, "0.2"), lleva(arroz, "0.15"))
	platoConPrecio(t, client, fondos.ID, "Ensalada", "11.80", lleva(lechuga, "1"))
	platoConPrecio(t, client, fondos.ID, "Chicha", "8")
	api := client.ActingAs(&admin)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/costo-por-plato"

	// Lomo saltado: 0.2 kg × 45 + 0.15 kg × 4.5 = 9.675; sin el 18 % de IGV se vende a 25.00.
	api.GetJSON(ruta).AssertOK().AssertJSONCount("data", 3).
		AssertJSONPath("data.2.nombre", "Lomo saltado").
		AssertJSONPath("data.2.categoria", "Fondos").
		AssertJSONPath("data.2.costo", "9.68").
		AssertJSONPath("data.2.precio_sin_igv", "25.00").
		AssertJSONPath("data.2.margen", "15.33").
		AssertJSONPath("data.2.food_cost", "38.70").
		AssertJSONPath("data.2.nivel", "cerca").
		AssertJSONPath("data.2.receta.0.insumo", "Lomo fino").
		AssertJSONPath("data.2.receta.0.subtotal", "9.0000").
		AssertJSONPath("data.2.receta.0.parte", "93.02").
		AssertJSONPath("data.2.receta.1.unidad", "kg").
		AssertJSONPath("data.2.receta.1.subtotal", "0.6750").
		AssertJSONPath("data.2.insumo_sin_costo", false).
		// Un insumo sin costo vuelve el costo engañoso: se avisa.
		AssertJSONPath("data.1.nombre", "Ensalada").
		AssertJSONPath("data.1.insumo_sin_costo", true).
		AssertJSONPath("data.1.receta.0.sin_costo", true).
		AssertJSONPath("data.1.food_cost", "0.00").
		// Sin receta no hay costo que medir.
		AssertJSONPath("data.0.nombre", "Chicha").
		AssertJSONPath("data.0.sin_receta", true).
		AssertJSONPath("data.0.nivel", "sin_receta").
		AssertJSONPath("data.0.food_cost", nil).
		AssertJSONPath("data.0.margen", nil).
		// Ponderado: 9.675 × 1.18 / (29.50 + 11.80); margen promedio de los dos con receta.
		AssertJSONPath("resumen.objetivo", "35.00").
		AssertJSONPath("resumen.food_cost", "27.64").
		AssertJSONPath("resumen.sobre_objetivo", 1).
		AssertJSONPath("resumen.sin_receta", 1).
		AssertJSONPath("resumen.margen_promedio", "12.67")

	api.GetJSON(ruta+"/"+itoa(lomo.ID)).AssertOK().
		AssertJSONPath("data.food_cost", "38.70").AssertJSONCount("data.receta", 2)
	api.GetJSON(ruta + "/999999").AssertNotFound()

	// Cuando sube el costo del insumo (una compra), sube el del plato.
	if _, err := model.Query[models.Insumo]().WhereEq("id", lomoFino.ID).Update(client.Context(), db.Values{"costo": "60"}); err != nil {
		t.Fatal(err)
	}
	api.GetJSON(ruta+"/"+itoa(lomo.ID)).AssertJSONPath("data.costo", "12.68").AssertJSONPath("data.nivel", "sobre")

	// El objetivo va de 1 a 100 y mueve el nivel de cada plato.
	objetivo := "/api/sucursales/" + itoa(sucursal.ID) + "/food-cost-objetivo"
	api.PutJSON(objetivo, map[string]any{"food_cost_objetivo": "0"}).AssertInvalid("food_cost_objetivo")
	api.PutJSON(objetivo, map[string]any{"food_cost_objetivo": "150"}).AssertInvalid("food_cost_objetivo")
	api.PutJSON(objetivo, map[string]any{}).AssertInvalid("food_cost_objetivo")
	api.PutJSON(objetivo, map[string]any{"food_cost_objetivo": "52"}).AssertOK().
		AssertJSONPath("data.food_cost_objetivo", "52.00")
	client.AssertDatabaseHas("sucursales", db.Values{"id": sucursal.ID, "food_cost_objetivo": "52.00"})
	api.GetJSON(ruta+"/"+itoa(lomo.ID)).AssertJSONPath("data.food_cost", "50.70").AssertJSONPath("data.nivel", "objetivo")

	// La web: el menú lleva a la sucursal activa; la pantalla y el cambio de objetivo desde ella.
	pagina := "/sucursales/" + itoa(sucursal.ID) + "/costo-por-plato"
	api.Get("/costo-por-plato").AssertRedirect(pagina)
	api.Get(pagina).AssertOK().AssertInertia("FoodCost/Index").AssertProp("resumen.objetivo", "52.00")
	client.ActingAs(&admin).From(pagina).
		PutJSON("/sucursales/"+itoa(sucursal.ID)+"/food-cost-objetivo", map[string]any{"food_cost_objetivo": "30"}).
		AssertRedirect(pagina)
	client.AssertDatabaseHas("sucursales", db.Values{"id": sucursal.ID, "food_cost_objetivo": "30.00"})

	// La carta de productos muestra el costo con la sucursal activa.
	api.Get("/productos").AssertOK().AssertInertia("Productos/Index").
		AssertProp("costos."+itoa(lomo.ID)+".food_cost", "50.70").
		AssertProp("costos."+itoa(lomo.ID)+".nivel", "sobre")
}

func TestCostoPorPlatoPidePermiso(t *testing.T) {
	client := tests.New(t)
	mozo := userWithRole(t, client, models.RoleMesero, "producto.list")
	lector := userWithRole(t, client, models.RoleCajero, "foodcost.list")
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	asignarSucursal(t, client, &lector, sucursal.ID)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/costo-por-plato"
	objetivo := map[string]any{"food_cost_objetivo": "30"}

	client.ActingAs(&mozo).GetJSON(ruta).AssertForbidden()
	client.ActingAs(&mozo).Get("/costo-por-plato").AssertForbidden()
	client.ActingAs(&lector).GetJSON(ruta).AssertOK()
	client.ActingAs(&lector).GetJSON("/api/sucursales/" + itoa(otra.ID) + "/costo-por-plato").AssertNotFound()
	client.ActingAs(&lector).PutJSON("/api/sucursales/"+itoa(sucursal.ID)+"/food-cost-objetivo", objetivo).AssertForbidden()
	client.AssertDatabaseHas("sucursales", db.Values{"id": sucursal.ID, "food_cost_objetivo": "35.00"})
}
