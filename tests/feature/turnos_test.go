package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosTurnos = []string{
	"turno.list", "turno.create", "turno.edit", "turno.delete", "turno.asignar", "asistencia.list", "asistencia.marcar",
}

func crearEmpleado(t *testing.T, client *laraveltest.Client, sucursalID int64, nombre, cargo string, activo bool) models.Empleado {
	t.Helper()
	return *crear(t, client, &models.Empleado{
		SucursalID: sucursalID, TipoDoc: "otro", Nombre: nombre, Cargo: cargo, Ingreso: date.Of(models.Ahora()),
		Sueldo: numeric.FromInt(1200), PeriodoPago: "mensual", Activo: activo,
	})
}

func turnoLlamado(t *testing.T, client *laraveltest.Client, nombre string) models.Turno {
	t.Helper()
	turno, err := model.Query[models.Turno]().WhereEq("nombre", nombre).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return turno
}

func TestTurnosHorarioSemanalYCobertura(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosTurnos...)
	lector := userWithRole(t, client, models.RoleMesero, "turno.list")
	centro, norte := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	ana := crearEmpleado(t, client, centro.ID, "Ana", "mozo", true)
	beto := crearEmpleado(t, client, centro.ID, "Beto", "mozo", true)
	caro := crearEmpleado(t, client, centro.ID, "Caro", "cajero", true)
	dani := crearEmpleado(t, client, centro.ID, "Dani", "mozo", false)
	ajeno := crearEmpleado(t, client, norte.ID, "Eva", "mozo", true)
	api := client.ActingAs(&admin)
	base := "/api/sucursales/" + itoa(centro.ID)

	api.PostJSON(base+"/turnos", map[string]any{"nombre": "", "inicio": "7:00", "fin": "25:00", "tolerancia": 500}).
		AssertInvalid("nombre", "inicio", "fin", "tolerancia")
	api.PostJSON(base+"/turnos", map[string]any{"nombre": "Mañana", "inicio": "07:00", "fin": "07:00"}).
		AssertInvalidMessage("fin", "El turno debe terminar a otra hora que la de inicio.")
	api.PostJSON(base+"/turnos", map[string]any{"nombre": "Mañana", "inicio": "07:00", "fin": "15:00", "tolerancia": 10, "activo": true}).
		AssertCreated().AssertJSONPath("data.inicio", "07:00")
	api.PostJSON(base+"/turnos", map[string]any{"nombre": "Mañana", "inicio": "08:00", "fin": "16:00"}).
		AssertInvalidMessage("nombre", "Ya hay un turno con ese nombre en esta sucursal.")
	api.PostJSON(base+"/turnos", map[string]any{"nombre": "Tarde", "inicio": "15:00", "fin": "23:00", "activo": true}).AssertCreated()
	manana, tarde := turnoLlamado(t, client, "Mañana"), turnoLlamado(t, client, "Tarde")

	// Cobertura: 2 mozos y 1 cajero todos los días; el domingo basta 1 mozo.
	cobertura := "/api/turnos/" + itoa(manana.ID) + "/coberturas"
	api.PutJSON(cobertura, map[string]any{"coberturas": []map[string]any{
		{"cargo": "mozo", "dia": 0, "minimo": 2}, {"cargo": "mozo", "dia": 0, "minimo": 3},
	}}).AssertInvalidMessage("coberturas.1.cargo", "Ese cargo ya está en la cobertura de ese día.")
	api.PutJSON(cobertura, map[string]any{"coberturas": []map[string]any{{"cargo": "piloto", "dia": 9, "minimo": 1}}}).
		AssertInvalid("coberturas.0.cargo", "coberturas.0.dia")
	api.PutJSON(cobertura, map[string]any{"coberturas": []map[string]any{
		{"cargo": "mozo", "dia": 0, "minimo": 2}, {"cargo": "cajero", "dia": 0, "minimo": 1}, {"cargo": "mozo", "dia": 7, "minimo": 1},
	}}).AssertOK().AssertJSONCount("data.coberturas", 3)

	lunes := models.Lunes(date.Of(models.Ahora()))
	asignar := base + "/turno-asignaciones"
	api.PutJSON(asignar, map[string]any{"asignaciones": []any{}}).AssertInvalid("asignaciones")
	api.PutJSON(asignar, map[string]any{"asignaciones": []map[string]any{{"empleado_id": ajeno.ID, "fecha": lunes, "turno_id": manana.ID}}}).
		AssertInvalidMessage("asignaciones.0.empleado_id", "Ese empleado no es de esta sucursal.")
	api.PutJSON(asignar, map[string]any{"asignaciones": []map[string]any{{"empleado_id": dani.ID, "fecha": lunes, "turno_id": manana.ID}}}).
		AssertInvalidMessage("asignaciones.0.empleado_id", "Dani está inactivo.")
	client.ActingAs(&lector).PutJSON(asignar, map[string]any{"asignaciones": []map[string]any{{"empleado_id": ana.ID, "fecha": lunes, "descanso": true}}}).
		AssertForbidden()

	api.PutJSON(asignar, map[string]any{"asignaciones": []map[string]any{
		{"empleado_id": ana.ID, "fecha": lunes, "turno_id": manana.ID},
		{"empleado_id": beto.ID, "fecha": lunes, "turno_id": manana.ID},
		{"empleado_id": caro.ID, "fecha": lunes, "descanso": true},
		{"empleado_id": ana.ID, "fecha": lunes.AddDays(1), "turno_id": manana.ID},
	}}).AssertOK().AssertJSONPath("data.desde", lunes.String()).AssertJSONCount("data.asignaciones", 4)

	// Lunes falta el cajero; martes, un mozo y el cajero; miércoles a sábado, 2 mozos y el cajero; el
	// domingo, 1 mozo y el cajero.
	api.GetJSON(asignar+"?semana="+lunes.AddDays(3).String()).AssertOK().
		AssertJSONPath("data.desde", lunes.String()).
		AssertJSONPath("data.hasta", lunes.AddDays(6).String()).
		AssertJSONCount("data.faltantes", 13).
		AssertJSONPath("data.faltantes.0.fecha", lunes.String()).
		AssertJSONPath("data.faltantes.0.cargo", "cajero").
		AssertJSONPath("data.faltantes.0.asignados", 0).
		AssertJSONPath("data.faltantes.1.cargo", "mozo").
		AssertJSONPath("data.faltantes.1.minimo", 2).
		AssertJSONPath("data.faltantes.1.asignados", 1).
		AssertJSONPath("data.faltantes.11.fecha", lunes.AddDays(6).String()).
		AssertJSONPath("data.faltantes.11.minimo", 1)

	// Vaciar una celda la borra.
	api.PutJSON(asignar, map[string]any{"asignaciones": []map[string]any{{"empleado_id": caro.ID, "fecha": lunes}}}).
		AssertOK().AssertJSONCount("data.asignaciones", 3)

	// Copiar la semana solo llena lo vacío.
	siguiente := lunes.AddDays(7)
	api.PutJSON(asignar, map[string]any{"asignaciones": []map[string]any{{"empleado_id": beto.ID, "fecha": siguiente, "turno_id": tarde.ID}}}).AssertOK()
	api.PostJSON(base+"/turno-copias", map[string]any{"semana": siguiente.AddDays(2)}).AssertOK().
		AssertJSONPath("copiadas", 2).AssertJSONCount("data.asignaciones", 3)
	client.AssertDatabaseHas("turno_asignaciones", map[string]any{"empleado_id": beto.ID, "fecha": siguiente, "turno_id": tarde.ID})
	client.AssertDatabaseHas("turno_asignaciones", map[string]any{"empleado_id": ana.ID, "fecha": siguiente.AddDays(1), "turno_id": manana.ID})
	api.PostJSON(base+"/turno-copias", map[string]any{"semana": lunes.AddDays(28)}).
		AssertInvalidMessage("semana", "La semana anterior no tiene horario que copiar.")

	// Un turno usado no se borra; uno nuevo sí.
	api.DeleteJSON("/api/turnos/" + itoa(manana.ID)).AssertInvalid("turno")
	api.PostJSON(base+"/turnos", map[string]any{"nombre": "Noche", "inicio": "23:00", "fin": "07:00"}).AssertCreated()
	api.DeleteJSON("/api/turnos/" + itoa(turnoLlamado(t, client, "Noche").ID)).AssertNoContent()

	api.Get("/sucursales/" + itoa(centro.ID) + "/turnos?semana=" + siguiente.String()).AssertOK()
	api.GetJSON("/api/sucursales/"+itoa(norte.ID)+"/turnos").AssertOK().AssertJSONCount("data", 0)
}

func TestAsistenciaSeComparaConElTurno(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosTurnos...)
	sucursal := client.Create(factories.Sucursal)
	ana := crearEmpleado(t, client, sucursal.ID, "Ana", "mozo", true)
	beto := crearEmpleado(t, client, sucursal.ID, "Beto", "mozo", true)
	caro := crearEmpleado(t, client, sucursal.ID, "Caro", "cajero", true)
	crearEmpleado(t, client, sucursal.ID, "Dani", "mozo", true)
	api := client.ActingAs(&admin)
	base := "/api/sucursales/" + itoa(sucursal.ID)

	api.PostJSON(base+"/turnos", map[string]any{"nombre": "Mañana", "inicio": "07:00", "fin": "15:00", "tolerancia": 10, "activo": true}).AssertCreated()
	manana := turnoLlamado(t, client, "Mañana")
	hoy := date.Of(models.Ahora())
	ayer := hoy.AddDays(-1)
	api.PutJSON(base+"/turno-asignaciones", map[string]any{"asignaciones": []map[string]any{
		{"empleado_id": ana.ID, "fecha": hoy, "turno_id": manana.ID},
		{"empleado_id": beto.ID, "fecha": hoy, "turno_id": manana.ID},
		{"empleado_id": caro.ID, "fecha": hoy, "descanso": true},
		{"empleado_id": ana.ID, "fecha": ayer, "turno_id": manana.ID},
	}}).AssertOK()

	corregir := func(e models.Empleado, entrada string) {
		api.PostJSON(base+"/asistencia", map[string]any{"empleado_id": e.ID}).AssertCreated()
		marca, err := model.Query[models.Asistencia]().WhereEq("empleado_id", e.ID).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		api.PutJSON("/api/asistencias/"+itoa(marca.ID), map[string]any{"entrada": entrada}).AssertOK()
	}
	corregir(ana, "07:25")
	corregir(beto, "07:05")

	// Por nombre: Ana llegó 25 min tarde (tolerancia 10), Beto dentro de la tolerancia, Caro descansa
	// y Dani no tiene turno.
	api.GetJSON(base+"/asistencia").AssertOK().
		AssertJSONPath("puntualidad.0.estado", "tardanza").
		AssertJSONPath("puntualidad.0.minutos_tarde", 25).
		AssertJSONPath("puntualidad.0.turno.nombre", "Mañana").
		AssertJSONPath("puntualidad.1.estado", "puntual").
		AssertJSONPath("puntualidad.1.minutos_tarde", 5).
		AssertJSONPath("puntualidad.2.estado", "descanso").
		AssertJSONPath("puntualidad.3.estado", "sin_turno")

	// Ayer Ana tenía turno y no marcó.
	api.GetJSON(base+"/asistencia?fecha="+ayer.String()).AssertOK().
		AssertJSONPath("puntualidad.0.estado", "falta").
		AssertJSONPath("puntualidad.1.estado", "sin_turno")

	api.Get("/sucursales/" + itoa(sucursal.ID) + "/asistencia").AssertOK()
}

func TestTardanzaDeUnTurnoQueCruzaLaMedianoche(t *testing.T) {
	noche := models.Turno{Inicio: "22:00", Fin: "06:00"}
	casos := map[string]int{"21:50": 0, "22:00": 0, "22:15": 15, "00:10": 130}
	for entrada, esperado := range casos {
		if got := noche.MinutosTarde(entrada); got != esperado {
			t.Errorf("entrada %s: %d minutos tarde, se esperaba %d", entrada, got, esperado)
		}
	}
}
