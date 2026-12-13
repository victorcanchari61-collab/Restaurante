package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosMerma = []string{"merma.list", "merma.create", "stock.list", "stock.movimiento"}

// ingresar entra stock a la sucursal como un lote con su costo y vencimiento.
func ingresar(t *testing.T, api *laraveltest.Client, sucursalID int64, insumo models.Insumo, cantidad, costo, vence, codigo string) models.InsumoLote {
	t.Helper()
	api.PostJSON("/api/sucursales/"+itoa(sucursalID)+"/inventario-movimientos", map[string]any{
		"insumo_id": insumo.ID, "tipo": "entrada", "cantidad": cantidad, "costo": costo, "vence_en": vence, "codigo": codigo,
	}).AssertCreated()
	lote, err := model.Query[models.InsumoLote]().WhereEq("codigo", codigo).First(api.Context())
	if err != nil {
		t.Fatal(err)
	}

	return lote
}

func TestMermaDeInsumoSaleDelStockAlCostoDeSusLotes(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosMerma...)
	sucursal := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	asignar(t, client, catalogo.Insumos, sucursal.ID, arroz.ID)
	api := client.ActingAs(&admin)
	l1 := ingresar(t, api, sucursal.ID, arroz, "10", "4", "2999-01-10", "L1")
	ingresar(t, api, sucursal.ID, arroz, "5", "6", "2999-01-05", "L2")
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/mermas"

	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "cantidad": "1", "motivo": "robo"}).AssertInvalid("motivo")
	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "cantidad": "1", "motivo": "otro"}).AssertInvalid("nota")
	api.PostJSON(ruta, map[string]any{"cantidad": "1", "motivo": "vencido"}).AssertInvalid("insumo_id")
	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "cantidad": "0", "motivo": "vencido"}).AssertInvalid("cantidad")

	// Sin stock suficiente no se registra nada.
	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "cantidad": "20", "motivo": "vencido"}).
		AssertInvalidMessage("cantidad", "No alcanza el stock: solo hay 15 kg de Arroz.")
	client.AssertDatabaseCount("mermas", 0)

	// Sale primero lo que vence antes: 5 kg a S/ 6 y 3 kg a S/ 4 → S/ 42.
	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "cantidad": "8", "motivo": "mal_estado", "nota": "Humedad"}).
		AssertCreated().
		AssertJSONPath("data.costo", "42.00").
		AssertJSONPath("data.descripcion", "Arroz").
		AssertJSONPath("data.items.0.cantidad", "8.000").
		AssertJSONPath("data.items.0.costo", "42.00")
	merma, err := model.Query[models.Merma]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": sucursal.ID, "cantidad": "7.000"})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"sucursal_id": sucursal.ID, "insumo_id": arroz.ID, "tipo": models.MovMerma, "cantidad": "-8.000", "saldo": "7.000",
		"motivo": "Merma #" + itoa(merma.ID) + ": Mal estado · Humedad",
	})

	// De un lote elegido, que debe alcanzar aunque haya más stock en otros.
	ingresar(t, api, sucursal.ID, arroz, "3", "5", "2999-02-01", "L3")
	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "lote_id": l1.ID, "cantidad": "8", "motivo": "accidente"}).
		AssertInvalidMessage("cantidad", "El lote elegido solo tiene 7 kg.")
	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "lote_id": l1.ID + 9999, "cantidad": "1", "motivo": "accidente"}).
		AssertInvalid("lote_id")
	api.PostJSON(ruta, map[string]any{"insumo_id": arroz.ID, "lote_id": l1.ID, "cantidad": "2", "motivo": "accidente"}).
		AssertCreated().AssertJSONPath("data.costo", "8.00").AssertJSONPath("data.lote_id", l1.ID)
	client.AssertDatabaseHas("insumo_lotes", db.Values{"id": l1.ID, "cantidad": "5.000"})

	// El listado se filtra por motivo e insumo y el reporte suma por motivo, insumo y sucursal.
	api.GetJSON(ruta).AssertOK().AssertJSONCount("data", 2)
	api.GetJSON(ruta+"?motivo=accidente").AssertOK().AssertJSONCount("data", 1)
	api.GetJSON(ruta+"?insumo="+itoa(arroz.ID+999)).AssertOK().AssertJSONCount("data", 0)
	api.GetJSON("/api/mermas/reporte").AssertOK().
		AssertJSONPath("data.total", "50.00").
		AssertJSONPath("data.veces", 2).
		AssertJSONPath("data.por_motivo.0.motivo", "mal_estado").
		AssertJSONPath("data.por_motivo.0.costo", "42.00").
		AssertJSONPath("data.por_insumo.0.nombre", "Arroz").
		AssertJSONPath("data.por_insumo.0.cantidad", "10.000").
		AssertJSONPath("data.por_sucursal.0.sucursal_id", sucursal.ID)

	// Dar de baja un lote también queda como merma (vencida si ya venció).
	api.PostJSON("/api/lotes/"+itoa(l1.ID)+"/baja", map[string]any{"motivo": "Roedores"}).AssertCreated().
		AssertJSONPath("data.tipo", models.MovMerma)
	client.AssertDatabaseHas("mermas", db.Values{
		"sucursal_id": sucursal.ID, "insumo_id": arroz.ID, "lote_id": l1.ID, "motivo": models.MermaOtro, "nota": "Roedores",
		"cantidad": "5.000", "costo": "20.00",
	})
}

func TestMermaDeUnPlatoGastaSuReceta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosMerma...)
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	lomoFino := insumoConCosto(t, client, "Lomo fino", "kg", "45")
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	asignar(t, client, catalogo.Insumos, sucursal.ID, lomoFino.ID, arroz.ID)
	fondos := crearCategoria(t, client, sucursal.ID, "Fondos")
	lomo := platoConPrecio(t, client, fondos.ID, "Lomo saltado", "29.50", lleva(lomoFino, "0.2"), lleva(arroz, "0.15"))
	chicha := platoConPrecio(t, client, fondos.ID, "Chicha", "8")
	ajena := platoConPrecio(t, client, crearCategoria(t, client, otra.ID, "Otros").ID, "Ceviche", "30", lleva(arroz, "1"))
	api := client.ActingAs(&admin)
	ingresar(t, api, sucursal.ID, lomoFino, "1", "50", "2999-01-01", "LOMO")
	ingresar(t, api, sucursal.ID, arroz, "0.5", "4", "2999-01-01", "ARROZ")
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/mermas"

	api.PostJSON(ruta, map[string]any{"producto_id": chicha.ID, "cantidad": "1", "motivo": "devolucion_cliente"}).
		AssertInvalidMessage("producto_id", "Este plato no tiene receta: registra la merma de sus insumos.")
	api.PostJSON(ruta, map[string]any{"producto_id": ajena.ID, "cantidad": "1", "motivo": "devolucion_cliente"}).
		AssertInvalid("producto_id")
	api.PostJSON(ruta, map[string]any{"producto_id": lomo.ID, "insumo_id": arroz.ID, "cantidad": "1", "motivo": "accidente"}).
		AssertInvalid("producto_id")

	// 4 porciones llevan 0.6 kg de arroz y solo hay 0.5: no se registra nada.
	api.PostJSON(ruta, map[string]any{"producto_id": lomo.ID, "cantidad": "4", "motivo": "preparacion_incorrecta"}).
		AssertInvalidMessage("cantidad", "No alcanza el stock: solo hay 0.5 kg de Arroz.")
	client.AssertDatabaseCount("mermas", 0)

	// 2 porciones: 0.4 kg de lomo a S/ 50 y 0.3 kg de arroz a S/ 4 → S/ 21.20.
	api.PostJSON(ruta, map[string]any{"producto_id": lomo.ID, "cantidad": "2", "motivo": "preparacion_incorrecta"}).
		AssertCreated().
		AssertJSONPath("data.descripcion", "Lomo saltado").
		AssertJSONPath("data.producto_id", lomo.ID).
		AssertJSONPath("data.costo", "21.20").
		AssertJSONCount("data.items", 2)
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": lomoFino.ID, "sucursal_id": sucursal.ID, "cantidad": "0.600"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": sucursal.ID, "cantidad": "0.200"})
	client.AssertDatabaseHas("merma_items", db.Values{"insumo_id": lomoFino.ID, "cantidad": "0.400", "costo": "20.00"})
	client.AssertDatabaseHas("merma_items", db.Values{"insumo_id": arroz.ID, "cantidad": "0.300", "costo": "1.20"})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"insumo_id": arroz.ID, "tipo": models.MovMerma, "cantidad": "-0.300",
	})
	api.GetJSON("/api/mermas/reporte?insumo="+itoa(lomoFino.ID)).AssertOK().
		AssertJSONCount("data.por_insumo", 1).
		AssertJSONPath("data.por_insumo.0.costo", "20.00")
}

func TestMermasPidenSesionYPermiso(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/mermas"
	client.GetJSON(ruta).AssertUnauthorized()

	cajero := userWithRole(t, client, models.RoleCajero, "stock.list")
	client.ActingAs(&cajero).GetJSON(ruta).AssertForbidden()
	client.ActingAs(&cajero).PostJSON(ruta, map[string]any{}).AssertForbidden()

	admin := userWithRole(t, client, models.RoleAdmin, permisosMerma...)
	otra := client.Create(factories.Sucursal)
	asignarSucursal(t, client, &admin, otra.ID)
	client.ActingAs(&admin).GetJSON(ruta).AssertNotFound()
	client.ActingAs(&admin).Get("/sucursales/" + itoa(otra.ID) + "/mermas").AssertOK().AssertInertia("Mermas/Index")
}
