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

func crearArea(t *testing.T, client *laraveltest.Client, sucursalID int64, nombre string) models.Area {
	t.Helper()
	area := models.Area{SucursalID: sucursalID, Nombre: nombre, Activo: true}
	if err := model.Create(client.Context(), &area); err != nil {
		t.Fatal(err)
	}

	return area
}

func crearMesa(t *testing.T, client *laraveltest.Client, areaID int64, numero string) models.Mesa {
	t.Helper()
	mesa := models.Mesa{AreaID: areaID, Numero: numero, Capacidad: 4, Forma: models.FormaCuadrada, Estado: models.MesaLibre}
	if err := model.Create(client.Context(), &mesa); err != nil {
		t.Fatal(err)
	}

	return mesa
}

func asignarSucursal(t *testing.T, client *laraveltest.Client, user *models.User, sucursalID int64) {
	t.Helper()
	user.SucursalID = &sucursalID
	if err := model.Save(client.Context(), user); err != nil {
		t.Fatal(err)
	}
}

func TestPlanoDeMesasSeMuestra(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "mesa.list")
	sucursal := client.Create(factories.Sucursal)
	area := crearArea(t, client, sucursal.ID, "Segundo piso")
	crearMesa(t, client, area.ID, "12")

	client.ActingAs(&mesero).Get("/mesas").AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/mesas")
	client.ActingAs(&mesero).Get("/sucursales/" + itoa(sucursal.ID) + "/mesas").
		AssertOK().
		AssertInertia("Mesas/Index").
		AssertSee("Segundo piso")
}

func TestMesasRequierenPermiso(t *testing.T) {
	client := tests.New(t)
	cocinero := userWithRole(t, client, models.RoleCocinero)
	sucursal := client.Create(factories.Sucursal)
	area := crearArea(t, client, sucursal.ID, "Terraza")

	client.ActingAs(&cocinero).Get("/sucursales/" + itoa(sucursal.ID) + "/mesas").AssertForbidden()
	client.ActingAs(&cocinero).Post("/areas/"+itoa(area.ID)+"/mesas", url.Values{"numero": {"1"}}).AssertForbidden()
	client.AssertDatabaseCount("mesas", 0)
}

func TestAreasSeCreanYNoSeRepitenEnLaSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "area.create")
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	crearArea(t, client, otra.ID, "Terraza")

	client.ActingAs(&admin).Post("/sucursales/"+itoa(sucursal.ID)+"/areas", url.Values{"nombre": {"Terraza"}, "orden": {"1"}, "activo": {"true"}}).
		AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/mesas")
	client.AssertDatabaseHas("areas", db.Values{"sucursal_id": sucursal.ID, "nombre": "Terraza"})

	client.ActingAs(&admin).Post("/sucursales/"+itoa(sucursal.ID)+"/areas", url.Values{"nombre": {"Terraza"}}).
		AssertInvalidMessage("nombre", "Ya existe un área con ese nombre en esta sucursal.")
}

func TestMesasSeCreanEditanYEliminan(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "mesa.create", "mesa.edit", "mesa.delete")
	sucursal := client.Create(factories.Sucursal)
	area := crearArea(t, client, sucursal.ID, "Primer piso")
	crearMesa(t, client, area.ID, "1")
	plano := "/sucursales/" + itoa(sucursal.ID) + "/mesas"

	client.ActingAs(&admin).Post("/areas/"+itoa(area.ID)+"/mesas", url.Values{"numero": {"1"}, "capacidad": {"4"}, "forma": {"cuadrada"}}).
		AssertInvalidMessage("numero", "Ya existe una mesa con ese número en esta área.")
	client.ActingAs(&admin).Post("/areas/"+itoa(area.ID)+"/mesas", url.Values{"numero": {"2"}, "capacidad": {"0"}, "forma": {"triangular"}}).
		AssertInvalid("capacidad", "forma")

	client.ActingAs(&admin).Post("/areas/"+itoa(area.ID)+"/mesas", url.Values{"numero": {"3"}, "capacidad": {"8"}, "forma": {"rectangular"}}).
		AssertRedirect(plano)
	client.AssertDatabaseHas("mesas", db.Values{"numero": "3", "forma": "rectangular"})
	client.ActingAs(&admin).Post("/areas/"+itoa(area.ID)+"/mesas", url.Values{"numero": {"2"}, "capacidad": {"6"}, "forma": {"redonda"}}).
		AssertRedirect(plano)
	nueva, err := model.Query[models.Mesa]().WhereEq("numero", "2").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if nueva.Estado != models.MesaLibre || nueva.PosicionX == 0 {
		t.Fatalf("mesa nueva: estado %q, posición %d", nueva.Estado, nueva.PosicionX)
	}

	client.ActingAs(&admin).Put("/mesas/"+itoa(nueva.ID), url.Values{"numero": {"2"}, "capacidad": {"8"}, "forma": {"redonda"}}).
		AssertRedirect(plano)
	client.ActingAs(&admin).Put("/mesas/"+itoa(nueva.ID)+"/posicion", url.Values{"posicion_x": {"500"}, "posicion_y": {"300"}}).
		AssertRedirect(plano)
	client.AssertDatabaseHas("mesas", db.Values{"id": nueva.ID, "capacidad": 8, "posicion_x": 500, "posicion_y": 300})

	client.ActingAs(&admin).Put("/mesas/"+itoa(nueva.ID)+"/posicion", url.Values{"posicion_x": {"5000"}, "posicion_y": {"0"}}).
		AssertInvalid("posicion_x")

	client.ActingAs(&admin).Delete("/mesas/" + itoa(nueva.ID)).AssertRedirect(plano)
	client.AssertDatabaseMissing("mesas", db.Values{"id": nueva.ID})
}

func TestMeseroCambiaElEstadoDeUnaMesa(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "mesa.estado")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "5")

	client.ActingAs(&mesero).Put("/mesas/"+itoa(mesa.ID)+"/estado", url.Values{"estado": {"rota"}}).AssertInvalid("estado")
	client.ActingAs(&mesero).Put("/mesas/"+itoa(mesa.ID)+"/estado", url.Values{"estado": {"ocupada"}}).
		AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/mesas")
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": "ocupada"})

	client.ActingAs(&mesero).Put("/mesas/"+itoa(mesa.ID), url.Values{"numero": {"9"}}).AssertForbidden()
}

func TestUsuarioDeOtraSucursalNoVeSusMesas(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "mesa.list", "mesa.estado")
	propia := client.Create(factories.Sucursal)
	ajena := client.Create(factories.Sucursal)
	asignarSucursal(t, client, &mesero, propia.ID)
	mesaAjena := crearMesa(t, client, crearArea(t, client, ajena.ID, "Salón").ID, "1")

	client.ActingAs(&mesero).Get("/mesas").AssertRedirect("/sucursales/" + itoa(propia.ID) + "/mesas")
	client.ActingAs(&mesero).Get("/sucursales/" + itoa(ajena.ID) + "/mesas").AssertNotFound()
	client.ActingAs(&mesero).Put("/mesas/"+itoa(mesaAjena.ID)+"/estado", url.Values{"estado": {"ocupada"}}).AssertNotFound()
	client.ActingAs(&mesero).GetJSON("/api/sucursales/" + itoa(ajena.ID) + "/areas").AssertNotFound()
	client.AssertDatabaseHas("mesas", db.Values{"id": mesaAjena.ID, "estado": "libre"})
}

func TestAPIDelPlanoDeMesas(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"mesa.list", "area.create", "area.edit", "area.delete", "mesa.create", "mesa.edit", "mesa.delete", "mesa.estado")
	api := client.ActingAs(&admin)
	sucursal := client.Create(factories.Sucursal)

	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/areas", map[string]any{"nombre": "Segundo piso", "orden": 2, "activo": true}).
		AssertCreated().
		AssertJSONPath("data.nombre", "Segundo piso")
	area, err := model.Query[models.Area]().WhereEq("nombre", "Segundo piso").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	api.PostJSON("/api/areas/"+itoa(area.ID)+"/mesas", map[string]any{"numero": "21", "capacidad": 2, "forma": "redonda"}).
		AssertCreated().
		AssertJSONPath("data.estado", "libre")
	mesa, err := model.Query[models.Mesa]().WhereEq("numero", "21").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	api.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/areas").
		AssertOK().
		AssertJSONPath("data.0.nombre", "Segundo piso").
		AssertJSONPath("data.0.mesas.0.numero", "21")

	api.PutJSON("/api/mesas/"+itoa(mesa.ID)+"/estado", map[string]any{"estado": "reservada"}).
		AssertOK().
		AssertJSONPath("data.estado", "reservada")
	api.PutJSON("/api/mesas/"+itoa(mesa.ID)+"/posicion", map[string]any{"posicion_x": 100, "posicion_y": 50}).
		AssertOK().
		AssertJSONPath("data.posicion_x", 100)
	api.PutJSON("/api/mesas/"+itoa(mesa.ID), map[string]any{"numero": "22", "capacidad": 4, "forma": "cuadrada"}).
		AssertOK().
		AssertJSONPath("data.numero", "22")
	api.PutJSON("/api/areas/"+itoa(area.ID), map[string]any{"nombre": "Piso 2", "orden": 2, "activo": true}).
		AssertOK().
		AssertJSONPath("data.nombre", "Piso 2")

	api.DeleteJSON("/api/areas/" + itoa(area.ID)).AssertNoContent()
	client.AssertDatabaseCount("mesas", 0)
}
