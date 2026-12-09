package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bitacora"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func registrosDeBitacora(t *testing.T, client *laraveltest.Client) []models.Bitacora {
	t.Helper()
	registros, err := model.Query[models.Bitacora]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return registros
}

func TestLosCambiosQuedanEnLaBitacora(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "gasto.list", "gasto.create", "gasto.anular")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	gastos := "/api/sucursales/" + itoa(sucursal.ID) + "/gastos"

	// Leer o mandar datos inválidos no cambia nada: no se anota.
	api.GetJSON(gastos).AssertOK()
	api.PostJSON(gastos, map[string]any{"categoria": "servicios"}).AssertInvalid("concepto")
	if n := len(registrosDeBitacora(t, client)); n != 0 {
		t.Fatalf("se anotaron %d registros sin que nada cambiara", n)
	}

	api.PostJSON(gastos, map[string]any{"categoria": "servicios", "concepto": "Gas", "monto": "20", "metodo": "efectivo"}).
		AssertCreated()
	gasto, err := model.Query[models.Gasto]().WhereEq("concepto", "Gas").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/gastos/"+itoa(gasto.ID)+"/anulacion", map[string]any{"motivo": "Registrado dos veces"}).AssertOK()

	registros := registrosDeBitacora(t, client)
	if len(registros) != 2 {
		t.Fatalf("se anotaron %d registros, se esperaban 2", len(registros))
	}
	creado, anulado := registros[0], registros[1]
	if creado.Accion != bitacora.Crear || creado.Modulo != "gastos" || creado.Canal != models.CanalAPI ||
		*creado.UserID != admin.ID || *creado.SucursalID != sucursal.ID || creado.Estado != 201 ||
		creado.Metodo != "POST" || creado.URI != "/api/sucursales/{sucursal}/gastos" ||
		*creado.Ruta != "api.gastos.store" || creado.Entrada.V["concepto"] != "Gas" {
		t.Errorf("el registro del gasto fue %+v", creado)
	}
	if anulado.Accion != bitacora.Anular || anulado.Modulo != "gastos" || anulado.Path != "/api/gastos/"+itoa(gasto.ID)+"/anulacion" ||
		anulado.Parametros.V["gasto"] != itoa(gasto.ID) || anulado.Entrada.V["motivo"] != "Registrado dos veces" {
		t.Errorf("el registro de la anulación fue %+v", anulado)
	}
}

func TestLosIntentosSinPermisoQuedanEnLaBitacora(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "gasto.list")
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&mesero).PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/gastos",
		map[string]any{"categoria": "servicios", "concepto": "Gas", "monto": "20", "metodo": "efectivo"}).
		AssertForbidden()

	client.AssertDatabaseHas("bitacora", db.Values{"user_id": mesero.ID, "modulo": "gastos", "accion": "crear", "estado": 403})
}

func TestLaBitacoraNoGuardaSecretos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "user.create")
	mesero := rolLlamado(t, client, models.RoleMesero)

	client.ActingAs(&admin).PostJSON("/api/usuarios", nuevoUsuario(mesero.ID)).AssertCreated()

	registros := registrosDeBitacora(t, client)
	if len(registros) != 1 {
		t.Fatalf("se anotaron %d registros, se esperaba 1", len(registros))
	}
	entrada := registros[0].Entrada.V
	if entrada["password"] != bitacora.Oculto || entrada["pin"] != bitacora.Oculto || entrada["name"] != "Rosa Quispe" ||
		registros[0].Accion != bitacora.Crear || registros[0].Modulo != "usuarios" || registros[0].SucursalID != nil {
		t.Errorf("el registro fue %+v", registros[0])
	}

	limpia := bitacora.Limpiar(map[string]any{
		"empresa": map[string]any{"clave_sol": "abc", "usuario_sol": "MODDATOS"},
		"nota":    strings.Repeat("x", 1000),
		"items":   make([]any, 80),
	})
	empresa := limpia["empresa"].(map[string]any)
	if empresa["clave_sol"] != bitacora.Oculto || empresa["usuario_sol"] != "MODDATOS" {
		t.Errorf("empresa quedó %v", empresa)
	}
	if n := len([]rune(limpia["nota"].(string))); n != 300 {
		t.Errorf("la nota quedó de %d caracteres", n)
	}
	if n := len(limpia["items"].([]any)); n != 51 {
		t.Errorf("la lista quedó de %d elementos", n)
	}
	enorme := map[string]any{}
	for i := range 100 {
		enorme[itoa(int64(i))] = strings.Repeat("y", 300)
	}
	if omitida := bitacora.Limpiar(enorme); len(omitida) != 1 || omitida["_omitido"] == nil {
		t.Errorf("una entrada enorme debe omitirse: %d campos", len(omitida))
	}
}

func TestEnLaWebSeAnotaLaSucursalElegida(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "gasto.create", "gasto.anular")
	sucursal := client.Create(factories.Sucursal)
	web := client.ActingAs(&admin).From("/dashboard")

	web.Put("/sucursal-activa", url.Values{"sucursal_id": {itoa(sucursal.ID)}}).AssertRedirect("/dashboard")
	gasto := models.Gasto{SucursalID: sucursal.ID, Categoria: "servicios", Concepto: "Luz", Metodo: "efectivo",
		TipoDoc: "ninguno", Estado: models.GastoRegistrado, Fecha: date.Of(models.Ahora())}
	if err := model.Create(client.Context(), &gasto); err != nil {
		t.Fatal(err)
	}
	web.Post("/gastos/"+itoa(gasto.ID)+"/anulacion", url.Values{"motivo": {"Error"}}).AssertRedirect("/dashboard")

	registros := registrosDeBitacora(t, client)
	if len(registros) != 1 {
		t.Fatalf("se anotaron %d registros, se esperaba 1 (elegir sucursal no se anota)", len(registros))
	}
	if r := registros[0]; r.Canal != models.CanalWeb || r.Accion != bitacora.Anular || r.SucursalID == nil ||
		*r.SucursalID != sucursal.ID || *r.Ruta != "gasto-anulaciones.store" {
		t.Errorf("el registro fue %+v", r)
	}
}

func TestLaBitacoraSeConsultaConFiltros(t *testing.T) {
	client := tests.New(t)
	auditor := userWithRole(t, client, models.RoleAdmin, "bitacora.list")
	otro := client.Create(factories.User)
	norte := client.Create(factories.Sucursal)
	sur := client.Create(factories.Sucursal)
	ctx := client.Context()
	anotar := func(user int64, sucursal int64, modulo, accion string, cuando time.Time) {
		t.Helper()
		registro := models.Bitacora{UserID: &user, SucursalID: &sucursal, Modulo: modulo, Accion: accion,
			Metodo: "POST", URI: "/" + modulo, Path: "/" + modulo, Canal: models.CanalWeb, Estado: 201, CreatedAt: cuando}
		if err := model.Create(ctx, &registro); err != nil {
			t.Fatal(err)
		}
	}
	ahora := time.Now()
	anotar(otro.ID, norte.ID, "gastos", "anular", ahora)
	anotar(otro.ID, sur.ID, "cajas", "cerrar", ahora)
	anotar(auditor.ID, norte.ID, "gastos", "crear", ahora)
	anotar(otro.ID, norte.ID, "gastos", "anular", ahora.AddDate(0, 0, -30))

	api := client.ActingAs(&auditor)
	api.GetJSON("/api/bitacora").AssertOK().AssertJSONCount("data", 3).
		AssertJSONPath("data.0.modulo", "gastos").AssertJSONPath("data.0.user.id", auditor.ID)
	api.GetJSON("/api/bitacora?modulo=gastos&accion=anular").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.sucursal.id", norte.ID)
	api.GetJSON("/api/bitacora?usuario_id="+itoa(otro.ID)).AssertOK().AssertJSONCount("data", 2)
	api.GetJSON("/api/bitacora?sucursal_id="+itoa(sur.ID)).AssertOK().AssertJSONCount("data", 1)
	hace := ahora.AddDate(0, 0, -31).Format("2006-01-02")
	api.GetJSON("/api/bitacora?desde="+hace).AssertOK().AssertJSONCount("data", 4)

	api.Get("/bitacora?accion=cerrar").AssertOK().AssertInertia("Bitacora/Index").
		AssertProp("filtros.accion", "cerrar").AssertProp("registros.0.modulo", "cajas")

	// Consultar no se anota, y quien tiene sucursal fija solo ve la suya.
	if n := len(registrosDeBitacora(t, client)); n != 4 {
		t.Fatalf("hay %d registros, se esperaban 4", n)
	}
	auditor.SucursalID = &sur.ID
	if err := model.Update(ctx, &auditor, db.Values{"sucursal_id": sur.ID}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&auditor).GetJSON("/api/bitacora?sucursal_id="+itoa(norte.ID)).AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.modulo", "cajas")
}

func TestLaBitacoraPidePermiso(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero)

	client.ActingAs(&mesero).Get("/bitacora").AssertForbidden()
	client.ActingAs(&mesero).GetJSON("/api/bitacora").AssertForbidden()
}

func TestLaBitacoraViejaSeBorra(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	for _, dias := range []int{400, 100, 1} {
		registro := models.Bitacora{Modulo: "gastos", Accion: "crear", Metodo: "POST", URI: "/gastos", Path: "/gastos",
			Canal: models.CanalWeb, Estado: 201, CreatedAt: time.Now().AddDate(0, 0, -dias)}
		if err := model.Create(ctx, &registro); err != nil {
			t.Fatal(err)
		}
	}

	client.Command("bitacora:limpiar").AssertSuccessful().AssertErrorOutputContains("Se borraron 1 registros")
	if n := len(registrosDeBitacora(t, client)); n != 2 {
		t.Fatalf("quedaron %d registros, se esperaban 2", n)
	}
	client.Command("bitacora:limpiar --dias=30").AssertSuccessful()
	if n := len(registrosDeBitacora(t, client)); n != 1 {
		t.Fatalf("quedaron %d registros, se esperaba 1", n)
	}
}
