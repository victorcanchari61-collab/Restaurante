package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosToma = []string{"toma.list", "toma.create", "toma.contar", "toma.cerrar", "toma.anular", "stock.movimiento"}

// conStock asigna el insumo a la sucursal y le da entrada.
func conStock(t *testing.T, client *laraveltest.Client, user *models.User, sucursalID int64, insumo models.Insumo, cantidad string) {
	t.Helper()
	asignar(t, client, catalogo.Insumos, sucursalID, insumo.ID)
	client.ActingAs(user).PostJSON("/api/sucursales/"+itoa(sucursalID)+"/inventario-movimientos",
		map[string]any{"insumo_id": insumo.ID, "tipo": "entrada", "cantidad": cantidad}).AssertCreated()
}

func ultimaToma(t *testing.T, client *laraveltest.Client, sucursalID int64) models.TomaInventario {
	t.Helper()
	toma, err := model.Query[models.TomaInventario]().
		WhereEq("sucursal_id", sucursalID).OrderByDesc("id").With("lineas").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return toma
}

func lineaDe(t *testing.T, toma models.TomaInventario, insumoID int64) models.TomaLinea {
	t.Helper()
	for _, l := range toma.Lineas {
		if l.InsumoID == insumoID {
			return l
		}
	}
	t.Fatalf("la toma #%d no tiene el insumo %d", toma.ID, insumoID)

	return models.TomaLinea{}
}

func TestTomaDeInventarioAjustaElStockALoContado(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosToma...)
	sucursal := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	aceite := insumoConCosto(t, client, "Aceite", "l", "10")
	detergente := models.Insumo{Nombre: "Detergente", Categoria: "limpieza", Unidad: "l", Activo: true}
	if err := model.Create(client.Context(), &detergente); err != nil {
		t.Fatal(err)
	}
	conStock(t, client, &admin, sucursal.ID, arroz, "10")
	conStock(t, client, &admin, sucursal.ID, aceite, "5")
	conStock(t, client, &admin, sucursal.ID, detergente, "3")
	// Un insumo que la sucursal ya no usa no se cuenta, aunque le quede stock.
	pescado := insumoConCosto(t, client, "Pescado", "kg", "20")
	crear(t, client, &models.InsumoStock{InsumoID: pescado.ID, SucursalID: sucursal.ID, Cantidad: numeric.MustParse("7")})
	api := client.ActingAs(&admin)
	tomas := "/api/sucursales/" + itoa(sucursal.ID) + "/tomas-inventario"

	// Se abre solo con los insumos de cocina, con su stock y costo de ese momento.
	api.PostJSON(tomas, map[string]any{"categoria": "joyas"}).AssertInvalid("categoria")
	api.PostJSON(tomas, map[string]any{"fecha": "2999-01-01"}).AssertInvalid("fecha")
	api.PostJSON(tomas, map[string]any{"categoria": "cocina", "responsable": "Rosa", "nota": "Cierre de mes"}).
		AssertCreated().
		AssertJSONPath("data.estado", models.TomaEnCurso).
		AssertJSONPath("data.responsable", "Rosa").
		AssertJSONPath("data.total_lineas", 2).
		AssertJSONCount("data.lineas", 2).
		AssertJSONPath("data.lineas.0.insumo.nombre", "Aceite").
		AssertJSONPath("data.lineas.1.stock_sistema", "10.000").
		AssertJSONPath("data.lineas.1.costo", "4.0000")
	toma := ultimaToma(t, client, sucursal.ID)
	enToma := "/api/tomas-inventario/" + itoa(toma.ID)

	// Solo una en curso por sucursal.
	api.PostJSON(tomas, map[string]any{}).
		AssertInvalidMessage("toma", "Ya hay una toma en curso (#"+itoa(toma.ID)+"): ciérrala o anúlala primero.")

	// Se cuenta de a pocos; lo no enviado queda como estaba y null lo deja sin contar.
	linArroz, linAceite := lineaDe(t, toma, arroz.ID), lineaDe(t, toma, aceite.ID)
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{{"id": linArroz.ID, "cantidad_contada": "-1"}}}).
		AssertInvalid("lineas.0.cantidad_contada")
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{{"id": 999999999, "cantidad_contada": "1"}}}).
		AssertInvalidMessage("lineas.0.id", "Esta línea no es de la toma.")
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{
		{"id": linArroz.ID, "cantidad_contada": "8"}, {"id": linAceite.ID, "cantidad_contada": "1"},
	}}).AssertOK()
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{{"id": linAceite.ID, "cantidad_contada": nil}}}).
		AssertOK().
		AssertJSONPath("data.contadas", 1).
		AssertJSONPath("data.faltante", "8.00").
		AssertJSONPath("data.sobrante", "0.00")
	client.AssertDatabaseHas("toma_inventario_lineas", db.Values{"id": linArroz.ID, "cantidad_contada": "8.000"})
	client.AssertDatabaseHas("toma_inventario_lineas", db.Values{"id": linAceite.ID, "cantidad_contada": nil})

	// Después de la foto sale 1 kg de arroz: al cerrar, el stock queda igual en lo contado.
	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/inventario-movimientos",
		map[string]any{"insumo_id": arroz.ID, "tipo": "salida", "cantidad": "1", "motivo": "Merma"}).AssertCreated()
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{{"id": linAceite.ID, "cantidad_contada": "6"}}}).
		AssertOK().AssertJSONPath("data.contadas", 2).AssertJSONPath("data.sobrante", "10.00")
	api.GetJSON(enToma).AssertOK().AssertJSONPath("data.contadas", 2)

	api.PostJSON(enToma+"/cierre", nil).AssertOK().
		AssertJSONPath("data.estado", models.TomaCerrada).
		AssertJSONPath("data.faltante", "4.00").
		AssertJSONPath("data.sobrante", "10.00")
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": sucursal.ID, "cantidad": "8.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": aceite.ID, "sucursal_id": sucursal.ID, "cantidad": "6.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": detergente.ID, "sucursal_id": sucursal.ID, "cantidad": "3.000"})
	motivo := "Toma de inventario #" + itoa(toma.ID)
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"insumo_id": arroz.ID, "tipo": models.MovAjuste, "cantidad": "-1.000", "saldo": "8.000", "motivo": motivo,
	})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"insumo_id": aceite.ID, "tipo": models.MovAjuste, "cantidad": "1.000", "saldo": "6.000", "motivo": motivo,
	})
	client.AssertDatabaseHas("toma_inventario_lineas", db.Values{
		"id": linArroz.ID, "stock_sistema": "10.000", "stock_cierre": "9.000", "ajuste": "-1.000",
	})
	client.AssertDatabaseMissing("toma_inventario_lineas", db.Values{"id": linArroz.ID, "inventario_movimiento_id": nil})

	// Cerrada ya no se cuenta, ni se cierra ni se anula otra vez; y se puede abrir otra.
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{{"id": linArroz.ID, "cantidad_contada": "1"}}}).
		AssertInvalidMessage("toma", "Esta toma ya no está en curso.")
	api.PostJSON(enToma+"/cierre", nil).AssertInvalid("toma")
	api.PostJSON(enToma+"/anulacion", map[string]any{"motivo": "Error"}).AssertInvalid("motivo")
	api.PostJSON(tomas, map[string]any{}).AssertCreated().AssertJSONPath("data.total_lineas", 3)
	api.GetJSON(tomas).AssertOK().AssertJSONCount("data", 2).AssertJSONPath("data.1.estado", models.TomaCerrada)
}

func TestTomaLoNoContadoNoSeAjusta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosToma...)
	sucursal := client.Create(factories.Sucursal)
	sal := insumoConCosto(t, client, "Sal", "kg", "2")
	azucar := insumoConCosto(t, client, "Azúcar", "kg", "3")
	papa := insumoConCosto(t, client, "Papa", "kg", "1.5")
	conStock(t, client, &admin, sucursal.ID, sal, "4")
	conStock(t, client, &admin, sucursal.ID, azucar, "2")
	asignar(t, client, catalogo.Insumos, sucursal.ID, papa.ID)
	api := client.ActingAs(&admin)

	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/tomas-inventario", map[string]any{}).AssertCreated()
	toma := ultimaToma(t, client, sucursal.ID)
	enToma := "/api/tomas-inventario/" + itoa(toma.ID)
	client.AssertDatabaseHas("toma_inventario_lineas", db.Values{"id": lineaDe(t, toma, papa.ID).ID, "stock_sistema": "0.000"})

	api.PostJSON(enToma+"/cierre", nil).AssertInvalidMessage("toma", "Aún no se contó ningún insumo.")

	// La sal se cuenta igual que el sistema (sin ajuste); el azúcar y la papa no se cuentan.
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{
		{"id": lineaDe(t, toma, sal.ID).ID, "cantidad_contada": "4"},
	}}).AssertOK()
	api.PostJSON(enToma+"/cierre", nil).AssertOK().
		AssertJSONPath("data.contadas", 1).AssertJSONPath("data.faltante", "0.00").AssertJSONPath("data.sobrante", "0.00")

	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": azucar.ID, "sucursal_id": sucursal.ID, "cantidad": "2.000"})
	client.AssertDatabaseHas("toma_inventario_lineas", db.Values{
		"id": lineaDe(t, toma, sal.ID).ID, "stock_cierre": "4.000", "ajuste": "0.000", "inventario_movimiento_id": nil,
	})
	client.AssertDatabaseHas("toma_inventario_lineas", db.Values{
		"id": lineaDe(t, toma, azucar.ID).ID, "cantidad_contada": nil, "stock_cierre": "2.000", "ajuste": nil,
	})
	client.AssertDatabaseMissing("inventario_movimientos", db.Values{"tipo": models.MovAjuste})
}

func TestTomaAnuladaNoTocaElStock(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosToma...)
	sucursal := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	conStock(t, client, &admin, sucursal.ID, arroz, "10")
	api := client.ActingAs(&admin)
	tomas := "/api/sucursales/" + itoa(sucursal.ID) + "/tomas-inventario"

	api.PostJSON(tomas, map[string]any{}).AssertCreated()
	toma := ultimaToma(t, client, sucursal.ID)
	enToma := "/api/tomas-inventario/" + itoa(toma.ID)
	api.PutJSON(enToma+"/conteo", map[string]any{"lineas": []map[string]any{
		{"id": toma.Lineas[0].ID, "cantidad_contada": "2"},
	}}).AssertOK()

	api.PostJSON(enToma+"/anulacion", map[string]any{}).AssertInvalid("motivo")
	api.PostJSON(enToma+"/anulacion", map[string]any{"motivo": "Se contó mal"}).AssertOK().
		AssertJSONPath("data.estado", models.TomaAnulada).AssertJSONPath("data.motivo_anulacion", "Se contó mal")
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": sucursal.ID, "cantidad": "10.000"})
	api.PostJSON(enToma+"/cierre", nil).AssertInvalid("toma")
	api.PostJSON(tomas, map[string]any{}).AssertCreated()
}

func TestTomasDesdeLaWeb(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosToma...)
	sucursal := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	conStock(t, client, &admin, sucursal.ID, arroz, "10")
	web := client.ActingAs(&admin)
	en := "/sucursales/" + itoa(sucursal.ID) + "/tomas-inventario"

	web.Get("/tomas-inventario").AssertRedirect(en)
	web.Get(en).AssertOK().AssertInertia("TomasInventario/Index")
	web.From(en).PostJSON(en, map[string]any{"categoria": "cocina"}).AssertRedirectContains("/tomas-inventario/")
	toma := ultimaToma(t, client, sucursal.ID)

	// Después de la foto entra más arroz: la pantalla de conteo lo muestra para el cierre.
	conStock(t, client, &admin, sucursal.ID, arroz, "2")
	web.Get("/tomas-inventario/"+itoa(toma.ID)).AssertOK().
		AssertInertia("TomasInventario/Show").
		AssertProp("toma.lineas.0.stock_sistema", "10.000").
		AssertProp("stock_actual."+itoa(arroz.ID), "12.000")
}

func TestTomasPidenPermisoYSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosToma...)
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	tomas := "/api/sucursales/" + itoa(sucursal.ID) + "/tomas-inventario"
	client.ActingAs(&admin).PostJSON(tomas, map[string]any{}).AssertUnprocessable().
		AssertInvalidMessage("categoria", "No hay insumos que contar en esa categoría.")
	asignar(t, client, catalogo.Insumos, sucursal.ID, arroz.ID)
	client.ActingAs(&admin).PostJSON(tomas, map[string]any{}).AssertCreated()
	toma := ultimaToma(t, client, sucursal.ID)
	enToma := "/api/tomas-inventario/" + itoa(toma.ID)
	conteo := map[string]any{"lineas": []map[string]any{{"id": toma.Lineas[0].ID, "cantidad_contada": "1"}}}

	client.GetJSON(tomas).AssertUnauthorized()

	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list")
	client.ActingAs(&mozo).GetJSON(tomas).AssertForbidden()
	client.ActingAs(&mozo).PostJSON(tomas, map[string]any{}).AssertForbidden()

	contador := userWithRole(t, client, "Almacenero", "toma.list", "toma.contar")
	almacen := client.ActingAs(&contador)
	almacen.GetJSON(enToma).AssertOK()
	almacen.PutJSON(enToma+"/conteo", conteo).AssertOK()
	almacen.PostJSON(enToma+"/cierre", nil).AssertForbidden()
	almacen.PostJSON(enToma+"/anulacion", map[string]any{"motivo": "x"}).AssertForbidden()

	ajeno := userWithRole(t, client, "Encargado", permisosToma...)
	asignarSucursal(t, client, &ajeno, otra.ID)
	client.ActingAs(&ajeno).GetJSON(tomas).AssertNotFound()
	client.ActingAs(&ajeno).GetJSON(enToma).AssertNotFound()
	client.ActingAs(&ajeno).PutJSON(enToma+"/conteo", conteo).AssertNotFound()
	client.ActingAs(&ajeno).PostJSON(enToma+"/cierre", nil).AssertNotFound()
}
