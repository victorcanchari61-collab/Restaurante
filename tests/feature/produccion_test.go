package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosProduccion = []string{"produccion.list", "produccion.create", "produccion.edit", "stock.movimiento", "foodcost.list"}

func TestProduccionGastaIngredientesYSumaElPreparadoAlCostoDeLoGastado(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosProduccion...)
	central := client.Create(factories.Sucursal)
	harina := insumoConCosto(t, client, "Harina", "kg", "3")
	huevo := insumoConCosto(t, client, "Huevo", "und", "0.5")
	masa := insumoConCosto(t, client, "Masa de pizza", "kg", "0")
	asignar(t, client, catalogo.Insumos, central.ID, harina.ID, huevo.ID)
	api := client.ActingAs(&admin)
	entradaConLote(t, api, central.ID, harina, "10", "3", "2999-01-10", "H1")
	entradaConLote(t, api, central.ID, huevo, "30", "0.5", "2999-01-10", "E1")

	// Una tanda (2 kg de harina y 6 huevos) rinde 5 kg de masa.
	receta := func(insumoID int64, rendimiento string, ingredientes ...map[string]any) map[string]any {
		return map[string]any{"insumo_id": insumoID, "rendimiento": rendimiento, "ingredientes": ingredientes}
	}
	conHarina := map[string]any{"insumo_id": harina.ID, "cantidad": "2"}
	conHuevo := map[string]any{"insumo_id": huevo.ID, "cantidad": "6"}
	api.PostJSON("/api/preparados", receta(masa.ID, "0", conHarina)).AssertInvalid("rendimiento")
	api.PostJSON("/api/preparados", receta(masa.ID, "5")).AssertInvalid("ingredientes")
	api.PostJSON("/api/preparados", receta(masa.ID, "5", map[string]any{"insumo_id": masa.ID, "cantidad": "1"})).
		AssertInvalid("ingredientes.0.insumo_id")
	api.PostJSON("/api/preparados", receta(masa.ID, "5", conHarina, conHarina)).AssertInvalid("ingredientes.1.insumo_id")
	api.PostJSON("/api/preparados", receta(masa.ID, "5", conHarina, conHuevo)).AssertCreated().
		AssertJSONPath("data.insumo.nombre", "Masa de pizza").
		AssertJSONCount("data.ingredientes", 2)
	api.PostJSON("/api/preparados", receta(masa.ID, "5", conHarina)).AssertInvalid("insumo_id")
	// Sin costo aún, la masa toma el de la receta: (2 × 3 + 6 × 0.5) / 5 = 1.80 el kg.
	client.AssertDatabaseHas("insumos", db.Values{"id": masa.ID, "costo": "1.8000"})
	preparado, err := model.Query[models.Preparado]().WhereEq("insumo_id", masa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.GetJSON("/api/preparados").AssertOK().AssertJSONCount("data", 1)

	ruta := "/api/sucursales/" + itoa(central.ID) + "/produccion"
	api.PostJSON(ruta, map[string]any{"preparado_id": preparado.ID, "cantidad": "10", "merma": "10"}).AssertInvalid("merma")
	api.PostJSON(ruta, map[string]any{"preparado_id": preparado.ID, "cantidad": "0"}).AssertInvalid("cantidad")

	// 10 kg gastan 4 kg de harina (S/ 12) y 12 huevos (S/ 6); se pierde 1 kg: entran 9 kg a S/ 2.
	api.PostJSON(ruta, map[string]any{
		"preparado_id": preparado.ID, "cantidad": "10", "merma": "1", "vence_en": "2999-01-03", "codigo": "M-1",
	}).AssertCreated().
		AssertJSONPath("data.producido", "9.000").
		AssertJSONPath("data.costo_total", "18.0000").
		AssertJSONPath("data.costo_unitario", "2.0000").
		AssertJSONCount("data.insumos", 2)
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": harina.ID, "sucursal_id": central.ID, "cantidad": "6.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": huevo.ID, "sucursal_id": central.ID, "cantidad": "18.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": masa.ID, "sucursal_id": central.ID, "cantidad": "9.000"})
	client.AssertDatabaseHas("insumo_lotes", db.Values{
		"insumo_id": masa.ID, "sucursal_id": central.ID, "cantidad": "9.000", "costo": "2.0000", "vence_en": "2999-01-03", "codigo": "M-1",
	})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{"insumo_id": harina.ID, "tipo": models.MovProduccion, "cantidad": "-4.000"})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{"insumo_id": masa.ID, "tipo": models.MovProduccion, "cantidad": "9.000"})
	client.AssertDatabaseHas("produccion_insumos", db.Values{"insumo_id": huevo.ID, "cantidad": "12.000", "costo": "0.5000", "subtotal": "6.0000"})
	client.AssertDatabaseHas("insumo_sucursal", db.Values{"insumo_id": masa.ID, "sucursal_id": central.ID})
	// El último costo de producción pasa a ser el de la masa.
	client.AssertDatabaseHas("insumos", db.Values{"id": masa.ID, "costo": "2.0000"})

	// Sin ingredientes suficientes no se produce nada.
	api.PostJSON(ruta, map[string]any{"preparado_id": preparado.ID, "cantidad": "20"}).
		AssertInvalidMessage("cantidad", "Falta stock de Harina (hay 6, se necesitan 8 kg), Huevo (hay 18, se necesitan 24 und).")
	client.AssertDatabaseCount("producciones", 1)
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": harina.ID, "sucursal_id": central.ID, "cantidad": "6.000"})

	api.GetJSON(ruta).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.insumo.nombre", "Masa de pizza")

	// El plato que lleva masa la costea a su último costo: 0.25 kg × 2 = 0.50.
	asignar(t, client, catalogo.Insumos, central.ID, masa.ID)
	pizzas := crearCategoria(t, client, central.ID, "Pizzas")
	platoConPrecio(t, client, pizzas.ID, "Pizza margarita", "23.60", lleva(masa, "0.25"))
	api.GetJSON("/api/sucursales/"+itoa(central.ID)+"/costo-por-plato").AssertOK().
		AssertJSONPath("data.0.costo", "0.50")
}

func TestRecetaDePreparadoSeEditaYSeBorra(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosProduccion...)
	tomate := insumoConCosto(t, client, "Tomate", "kg", "4")
	ajo := insumoConCosto(t, client, "Ajo", "kg", "10")
	salsa := insumoConCosto(t, client, "Salsa de tomate", "l", "7")
	api := client.ActingAs(&admin)
	api.PostJSON("/api/preparados", map[string]any{
		"insumo_id": salsa.ID, "rendimiento": "2", "ingredientes": []map[string]any{{"insumo_id": tomate.ID, "cantidad": "3"}},
	}).AssertCreated()
	// Ya tenía costo: no se toca.
	client.AssertDatabaseHas("insumos", db.Values{"id": salsa.ID, "costo": "7.0000"})
	preparado, err := model.Query[models.Preparado]().WhereEq("insumo_id", salsa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	en := "/api/preparados/" + itoa(preparado.ID)
	api.PutJSON(en, map[string]any{"rendimiento": "4", "nota": "Sofreír primero", "ingredientes": []map[string]any{
		{"insumo_id": tomate.ID, "cantidad": "5"}, {"insumo_id": ajo.ID, "cantidad": "0.1"},
	}}).AssertOK().
		AssertJSONPath("data.rendimiento", "4.000").
		AssertJSONPath("data.nota", "Sofreír primero").
		AssertJSONCount("data.ingredientes", 2)
	client.AssertDatabaseCount("preparado_ingredientes", 2)

	api.DeleteJSON(en).AssertNoContent()
	client.AssertDatabaseCount("preparados", 0)
	client.AssertDatabaseHas("insumos", db.Values{"id": salsa.ID})

	cocinero := userWithRole(t, client, models.RoleAdmin, "produccion.list")
	client.ActingAs(&cocinero).PostJSON("/api/preparados", map[string]any{}).AssertForbidden()
	client.GetJSON("/api/preparados").AssertUnauthorized()
}

func TestProduccionPideSesionYPermiso(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/produccion"
	client.GetJSON(ruta).AssertUnauthorized()

	mozo := userWithRole(t, client, models.RoleAdmin, "stock.list")
	client.ActingAs(&mozo).GetJSON(ruta).AssertForbidden()

	ajeno := userWithRole(t, client, models.RoleAdmin, permisosProduccion...)
	asignarSucursal(t, client, &ajeno, otra.ID)
	client.ActingAs(&ajeno).GetJSON(ruta).AssertNotFound()

	admin := userWithRole(t, client, models.RoleAdmin, permisosProduccion...)
	client.ActingAs(&admin).Get("/sucursales/" + itoa(sucursal.ID) + "/produccion").
		AssertOK().AssertInertia("Produccion/Index")
}
