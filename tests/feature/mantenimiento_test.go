package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/alertas"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosMantenimiento = []string{
	"mantenimiento.list", "mantenimiento.create", "mantenimiento.edit", "mantenimiento.delete", "mantenimiento.registrar",
}

func crearBien(t *testing.T, client *laraveltest.Client, sucursalID int64, codigo, estado string) models.Activo {
	t.Helper()
	return *crear(t, client, &models.Activo{
		SucursalID: sucursalID, Codigo: codigo, Nombre: "Bien " + codigo, Categoria: "cocina", Cantidad: 1, Estado: estado,
	})
}

func dia(n int) string {
	return enDias(n).String()
}

func TestPlanesDeMantenimiento(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, append(permisosMantenimiento, "activo.list")...)
	centro, norte := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	campana := crearBien(t, client, centro.ID, "CAM-01", models.ActivoBueno)
	ajeno := crearBien(t, client, norte.ID, "CAM-02", models.ActivoBueno)
	roto := crearBien(t, client, centro.ID, "LIC-01", models.ActivoBaja)
	api := client.ActingAs(&admin)
	planes := "/api/sucursales/" + itoa(centro.ID) + "/planes-mantenimiento"

	api.PostJSON(planes, map[string]any{"tarea": "", "cada": 0, "unidad": "anios"}).
		AssertInvalid("activo_id", "tarea", "cada", "unidad")
	api.PostJSON(planes, map[string]any{"activo_id": ajeno.ID, "tarea": "Limpieza", "cada": 2, "unidad": "semanas"}).
		AssertInvalidMessage("activo_id", "Ese bien no es de esta sucursal.")
	api.PostJSON(planes, map[string]any{"activo_id": roto.ID, "tarea": "Limpieza", "cada": 2, "unidad": "semanas"}).
		AssertInvalidMessage("activo_id", "Ese bien ya fue dado de baja.")

	// Sin desde, cuenta desde hoy; los meses se cortan al fin de mes.
	api.PostJSON(planes, map[string]any{"activo_id": campana.ID, "tarea": " Limpieza de campana ", "cada": 2, "unidad": "semanas"}).
		AssertCreated().
		AssertJSONPath("data.tarea", "Limpieza de campana").
		AssertJSONPath("data.desde", dia(0)).
		AssertJSONPath("data.proxima_en", dia(14)).
		AssertJSONPath("data.activo", true)
	api.PostJSON(planes, map[string]any{
		"activo_id": campana.ID, "tarea": "Cambio de filtro", "cada": 1, "unidad": "meses", "desde": "2026-01-31",
		"costo_estimado": "80", "responsable_id": admin.ID,
	}).AssertCreated().AssertJSONPath("data.proxima_en", "2026-02-28").AssertJSONPath("data.costo_estimado", "80.00")

	filtro, err := model.Query[models.MantenimientoPlan]().WhereEq("tarea", "Cambio de filtro").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	plan := "/api/planes-mantenimiento/" + itoa(filtro.ID)

	// Al cambiar la frecuencia se recalcula la próxima; el bien no cambia.
	api.PutJSON(plan, map[string]any{
		"activo_id": ajeno.ID, "tarea": "Cambio de filtro", "cada": 10, "unidad": "dias", "desde": "2026-01-31", "activo": false,
	}).AssertOK().
		AssertJSONPath("data.activo_id", campana.ID).
		AssertJSONPath("data.proxima_en", "2026-02-10").
		AssertJSONPath("data.activo", false).
		AssertJSONPath("data.costo_estimado", nil)

	// Los activos primero y el que toca antes arriba; el bien también los trae.
	api.GetJSON(planes).AssertOK().AssertJSONCount("data", 2).
		AssertJSONPath("data.0.tarea", "Limpieza de campana").
		AssertJSONPath("data.0.bien.codigo", "CAM-01").
		AssertJSONPath("data.1.tarea", "Cambio de filtro")
	api.GetJSON("/api/activos/"+itoa(campana.ID)).AssertOK().AssertJSONCount("data.planes", 2)

	// Un plan sin mantenimientos se borra; uno usado se desactiva.
	limpieza, err := model.Query[models.MantenimientoPlan]().WhereEq("tarea", "Limpieza de campana").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	crear(t, client, &models.Mantenimiento{
		SucursalID: centro.ID, ActivoID: campana.ID, PlanID: &limpieza.ID, Tipo: models.MantenimientoPreventivo,
		Fecha: date.Of(models.Ahora()), Descripcion: "Limpieza", TipoDoc: "ninguno",
	})
	api.DeleteJSON("/api/planes-mantenimiento/"+itoa(limpieza.ID)).
		AssertInvalidMessage("plan", "Este plan ya tiene mantenimientos registrados: desactívalo en vez de borrarlo.")
	api.DeleteJSON(plan).AssertNoContent()
	client.AssertDatabaseMissing("mantenimiento_planes", db.Values{"id": filtro.ID})
}

func TestMantenimientoPreventivoAvanzaElPlan(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, append(permisosMantenimiento, "activo.list", "activo.delete")...)
	sucursal := client.Create(factories.Sucursal)
	horno := crearBien(t, client, sucursal.ID, "HOR-01", models.ActivoBueno)
	api := client.ActingAs(&admin)

	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/planes-mantenimiento", map[string]any{
		"activo_id": horno.ID, "tarea": "Calibrar termostato", "cada": 30, "unidad": "dias", "desde": dia(-40),
	}).AssertCreated().AssertJSONPath("data.proxima_en", dia(-10))
	plan, err := model.Query[models.MantenimientoPlan]().WhereEq("activo_id", horno.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	registrar := "/api/sucursales/" + itoa(sucursal.ID) + "/mantenimientos"
	api.PostJSON(registrar, map[string]any{"plan_id": plan.ID, "fecha": dia(1)}).
		AssertInvalidMessage("fecha", "La fecha no puede ser futura.")
	api.PostJSON(registrar, map[string]any{"plan_id": 999999}).AssertInvalidMessage("plan_id", "Ese plan no existe.")

	// Sin descripción, va la tarea del plan; la próxima cuenta desde lo hecho.
	api.PostJSON(registrar, map[string]any{"plan_id": plan.ID, "fecha": dia(-2), "costo": "45"}).
		AssertCreated().
		AssertJSONPath("data.tipo", "preventivo").
		AssertJSONPath("data.descripcion", "Calibrar termostato").
		AssertJSONPath("data.activo_id", horno.ID).
		AssertJSONPath("data.costo", "45.00").
		AssertJSONPath("data.gasto_id", nil)
	client.AssertDatabaseHas("mantenimiento_planes", db.Values{"id": plan.ID, "ultimo_en": dia(-2), "proxima_en": dia(28)})
	client.AssertDatabaseHas("activo_movimientos", db.Values{
		"activo_id": horno.ID, "tipo": "mantenimiento", "detalle": "Preventivo: Calibrar termostato (S/ 45.00)",
	})
	client.AssertDatabaseCount("gastos", 0)

	// Uno anotado tarde no hace retroceder al plan.
	api.PostJSON(registrar, map[string]any{"plan_id": plan.ID, "fecha": dia(-5), "descripcion": "Revisión atrasada"}).AssertCreated()
	client.AssertDatabaseHas("mantenimiento_planes", db.Values{"id": plan.ID, "ultimo_en": dia(-2), "proxima_en": dia(28)})

	// Con mantenimientos, el bien ya tiene historia y no se borra.
	api.DeleteJSON("/api/activos/" + itoa(horno.ID)).AssertInvalid("activo")

	// Un plan desactivado no se cumple.
	if _, err := model.Query[models.MantenimientoPlan]().WhereEq("id", plan.ID).Update(client.Context(), db.Values{"activo": false}); err != nil {
		t.Fatal(err)
	}
	api.PostJSON(registrar, map[string]any{"plan_id": plan.ID}).AssertInvalidMessage("plan_id", "Ese plan está desactivado.")

	api.GetJSON("/api/planes-mantenimiento/"+itoa(plan.ID)).AssertOK().AssertJSONCount("data.mantenimientos", 2)
}

func TestMantenimientoCorrectivoComoGastoEnPartes(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, append(permisosMantenimiento, "cuenta.create")...)
	sucursal := client.Create(factories.Sucursal)
	cocina := crearBien(t, client, sucursal.ID, "COC-01", models.ActivoMalogrado)
	otro := crearBien(t, client, sucursal.ID, "REF-01", models.ActivoBueno)
	ctx := client.Context()
	api := client.ActingAs(&admin)
	registrar := "/api/sucursales/" + itoa(sucursal.ID) + "/mantenimientos"

	api.PostJSON(registrar, map[string]any{"costo": "10"}).AssertInvalid("activo_id", "descripcion")
	api.PostJSON(registrar, map[string]any{"activo_id": cocina.ID, "descripcion": "Cambio de válvula", "estado": "baja"}).
		AssertInvalid("estado")

	reparacion := map[string]any{
		"activo_id": cocina.ID, "descripcion": "Cambio de válvula", "costo": "0", "estado": "bueno",
		"gasto": true, "metodo": "efectivo", "desde_caja": true, "tipo_doc": "boleta", "numero": "B001-77",
	}
	api.PostJSON(registrar, reparacion).
		AssertInvalidMessage("costo", "Para registrarlo como gasto, el costo debe ser mayor que 0.")
	reparacion["costo"] = "120"
	api.PostJSON(registrar, reparacion).AssertInvalidMessage("desde_caja", "No hay caja abierta en esta sucursal.")
	client.AssertDatabaseCount("mantenimientos", 0)

	caja := crear(t, client, &models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta})
	api.PostJSON("/api/bancos", map[string]any{"nombre": "BCP soles", "tipo": "banco", "banco": "BCP", "activo": true}).AssertCreated()
	bcp, err := model.Query[models.Cuenta]().WhereEq("nombre", "BCP soles").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// S/ 50 en efectivo de la caja y S/ 70 por transferencia.
	delete(reparacion, "metodo")
	delete(reparacion, "desde_caja")
	reparacion["pagos"] = []map[string]any{
		{"metodo": "efectivo", "monto": "50", "desde_caja": true},
		{"metodo": "transferencia", "monto": "60", "cuenta_id": bcp.ID, "operacion": "777"},
	}
	api.PostJSON(registrar, reparacion).AssertInvalidMessage("pagos", "Los pagos suman S/ 110.00 y el total es S/ 120.00.")
	reparacion["pagos"].([]map[string]any)[1]["monto"] = "70"
	api.PostJSON(registrar, reparacion).AssertCreated().
		AssertJSONPath("data.tipo", "correctivo").
		AssertJSONPath("data.costo", "120.00").
		AssertJSONPath("data.numero", "B001-77")

	m, err := model.Query[models.Mantenimiento]().WhereEq("activo_id", cocina.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if m.GastoID == nil {
		t.Fatal("el mantenimiento debería tener su gasto")
	}
	client.AssertDatabaseHas("gastos", db.Values{
		"id": *m.GastoID, "sucursal_id": sucursal.ID, "categoria": "mantenimiento", "concepto": "COC-01 · Cambio de válvula",
		"monto": "120.00", "metodo": "mixto", "tipo_doc": "boleta", "numero": "B001-77", "estado": "registrado",
	})
	client.AssertDatabaseHas("caja_movimientos", db.Values{
		"caja_id": caja.ID, "tipo": "egreso", "monto": "50.00", "concepto": "Gasto: COC-01 · Cambio de válvula",
	})
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"cuenta_id": bcp.ID, "origen": "gasto", "operacion": "777", "monto": "70.00"})

	// El bien quedó bueno y su hoja de vida lo cuenta.
	client.AssertDatabaseHas("activos", db.Values{"id": cocina.ID, "estado": "bueno"})
	client.AssertDatabaseHas("activo_movimientos", db.Values{
		"activo_id": cocina.ID, "tipo": "mantenimiento",
		"detalle": "Correctivo: Cambio de válvula (S/ 120.00); Estado: malogrado → bueno",
	})

	// El historial se filtra por bien, tipo y fechas.
	api.PostJSON(registrar, map[string]any{"activo_id": otro.ID, "descripcion": "Recarga de gas", "fecha": dia(-10)}).AssertCreated()
	api.GetJSON(registrar).AssertOK().AssertJSONCount("data", 2).AssertJSONPath("data.0.bien.codigo", "COC-01")
	api.GetJSON(registrar+"?activo_id="+itoa(otro.ID)).AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.descripcion", "Recarga de gas")
	api.GetJSON(registrar+"?tipo=preventivo").AssertOK().AssertJSONCount("data", 0)
	api.GetJSON(registrar+"?desde="+dia(-3)).AssertOK().AssertJSONCount("data", 1)
	api.GetJSON(registrar+"?tipo=otro").AssertOK().AssertJSONCount("data", 2)
}

func TestMantenimientoPermisosYSucursales(t *testing.T) {
	client := tests.New(t)
	centro, norte := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	admin := userWithRole(t, client, models.RoleAdmin, permisosMantenimiento...)
	mozo := userWithRole(t, client, "Mozo", "mantenimiento.list")
	encargado := userWithRole(t, client, "Encargado", permisosMantenimiento...)
	if _, err := model.Query[models.User]().WhereEq("id", encargado.ID).Update(client.Context(), db.Values{"sucursal_id": norte.ID}); err != nil {
		t.Fatal(err)
	}
	encargado.SucursalID = &norte.ID

	bien := crearBien(t, client, centro.ID, "MES-01", models.ActivoBueno)
	plan := crear(t, client, &models.MantenimientoPlan{
		ActivoID: bien.ID, Tarea: "Ajustar patas", Cada: 1, Unidad: models.CadaMeses,
		Desde: date.Of(models.Ahora()), ProximaEn: *enDias(30), Activo: true,
	})
	centroPlanes := "/api/sucursales/" + itoa(centro.ID) + "/planes-mantenimiento"
	nuevo := map[string]any{"activo_id": bien.ID, "tarea": "Pintar", "cada": 6, "unidad": "meses"}

	sinPermiso := client.ActingAs(&mozo)
	sinPermiso.GetJSON(centroPlanes).AssertOK().AssertJSONCount("data", 1)
	sinPermiso.PostJSON(centroPlanes, nuevo).AssertForbidden()
	sinPermiso.PutJSON("/api/planes-mantenimiento/"+itoa(plan.ID), nuevo).AssertForbidden()
	sinPermiso.DeleteJSON("/api/planes-mantenimiento/" + itoa(plan.ID)).AssertForbidden()
	sinPermiso.PostJSON("/api/sucursales/"+itoa(centro.ID)+"/mantenimientos", map[string]any{"plan_id": plan.ID}).AssertForbidden()

	// Quien trabaja en otra sucursal no ve ni toca lo de esta.
	otro := client.ActingAs(&encargado)
	otro.GetJSON(centroPlanes).AssertNotFound()
	otro.GetJSON("/api/planes-mantenimiento/" + itoa(plan.ID)).AssertNotFound()
	otro.PutJSON("/api/planes-mantenimiento/"+itoa(plan.ID), nuevo).AssertNotFound()
	otro.PostJSON("/api/sucursales/"+itoa(norte.ID)+"/mantenimientos", map[string]any{"plan_id": plan.ID}).
		AssertInvalidMessage("plan_id", "Ese bien no es de esta sucursal.")
	otro.PostJSON("/api/sucursales/"+itoa(norte.ID)+"/planes-mantenimiento", nuevo).
		AssertInvalidMessage("activo_id", "Ese bien no es de esta sucursal.")

	panel := client.ActingAs(&admin)
	panel.Get("/mantenimiento").AssertRedirectContains("/mantenimiento")
	panel.Get("/sucursales/"+itoa(centro.ID)+"/mantenimiento?tipo=correctivo").AssertOK().
		AssertInertia("Mantenimiento/Index").
		AssertProp("planes.0.tarea", "Ajustar patas").
		AssertProp("filtros.tipo", "correctivo")
	panel.From("/sucursales/"+itoa(centro.ID)+"/mantenimiento").
		PostJSON("/sucursales/"+itoa(centro.ID)+"/planes-mantenimiento", nuevo).AssertRedirectBack()
	client.AssertDatabaseHas("mantenimiento_planes", db.Values{"activo_id": bien.ID, "tarea": "Pintar"})
}

func TestAlertaDeMantenimiento(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	jefe := userWithRole(t, client, models.RoleAdmin, "mantenimiento.list")
	bien := crearBien(t, client, sucursal.ID, "CAM-01", models.ActivoBueno)
	deBaja := crearBien(t, client, sucursal.ID, "CAM-02", models.ActivoBaja)

	plan := func(b models.Activo, proxima int, activo bool) {
		crear(t, client, &models.MantenimientoPlan{
			ActivoID: b.ID, Tarea: "Limpieza", Cada: 1, Unidad: models.CadaSemanas,
			Desde: *enDias(-30), ProximaEn: *enDias(proxima), Activo: activo,
		})
	}
	plan(bien, -1, true)
	plan(bien, -20, true)
	plan(bien, 0, true)
	plan(bien, models.DiasMantenimiento, true)
	plan(bien, models.DiasMantenimiento+1, true)
	plan(bien, -5, false)
	plan(deBaja, -5, true)

	lista := alertasDe(t, client, jefe)
	clave := "@" + itoa(sucursal.ID)
	if a := lista[alertas.MantenimientoVencido+clave]; a.Cantidad != 2 || a.Severidad != alertas.Critica ||
		a.Titulo != "Mantenimiento vencido" || a.Link != "/sucursales/"+itoa(sucursal.ID)+"/mantenimiento" {
		t.Errorf("mantenimiento vencido = %+v", a)
	}
	if a := lista[alertas.MantenimientoPorVencer+clave]; a.Cantidad != 2 || a.Severidad != alertas.Advertencia {
		t.Errorf("mantenimiento por vencer = %+v", a)
	}
	if len(lista) != 2 {
		t.Errorf("se esperaban 2 alertas, hay %d: %+v", len(lista), lista)
	}

	client.ActingAs(&jefe).Get("/dashboard").AssertOK().AssertProp("avisos", map[string]int{"/mantenimiento": 4})

	cajero := userWithRole(t, client, "Cajero", "caja.list")
	if lista := alertasDe(t, client, cajero); len(lista) != 0 {
		t.Errorf("sin mantenimiento.list no debería ver alertas de mantenimiento: %+v", lista)
	}
}
