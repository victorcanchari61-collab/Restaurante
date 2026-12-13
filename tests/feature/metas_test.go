package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/handlers/metas"
	"app/handlers/reportes"
	"app/models"
	"app/tests"
)

func lima(dia, hora int, mes time.Month, anio int) time.Time {
	return time.Date(anio, mes, dia, hora, 0, 0, 0, models.Lima)
}

func decimal(t *testing.T, nombre string, d *numeric.Decimal, esperado string) {
	t.Helper()
	if esperado == "" {
		if d != nil {
			t.Errorf("%s = %s, se esperaba nil", nombre, d)
		}
		return
	}
	if d == nil || d.Cmp(numeric.MustParse(esperado)) != 0 {
		t.Errorf("%s = %v, se esperaba %s", nombre, d, esperado)
	}
}

func TestCumplimientoYProyeccionDeLaMeta(t *testing.T) {
	diciembre := lima(1, 0, time.December, 2026)
	vendido := func(monto string) reportes.Reporte {
		return reportes.Reporte{Vendido: numeric.MustParse(monto), Pedidos: 20, Promedio: numeric.MustParse("50"),
			PorDia: []reportes.Dia{{Fecha: "2026-12-03", Vendido: numeric.MustParse("400"), Pedidos: 8}}}
	}

	// Parejo: S/ 3100 en 31 días son S/ 100 por día. Al día 10 se esperaban S/ 1000.
	parejo := &models.MetaVenta{Mes: "2026-12", Monto: numeric.MustParse("3100")}
	a := metas.Calcular(parejo, vendido("1000"), diciembre, lima(10, 15, time.December, 2026))
	if a.DiasMes != 31 || a.DiasTranscurridos != 10 || a.DiasRestantes != 22 || len(a.Dias) != 31 {
		t.Fatalf("días = %d/%d/%d (%d)", a.DiasMes, a.DiasTranscurridos, a.DiasRestantes, len(a.Dias))
	}
	decimal(t, "cumplimiento", a.Cumplimiento, "32.26")
	decimal(t, "meta a la fecha", a.MetaALaFecha, "1000")
	decimal(t, "ritmo", a.Ritmo, "100")
	decimal(t, "proyección", a.Proyeccion, "3100")
	decimal(t, "proyección %", a.ProyeccionCumplimiento, "100")
	decimal(t, "faltante", a.Faltante, "2100")
	decimal(t, "por día", a.NecesarioPorDia, "95.45")
	decimal(t, "meta del 1", a.Dias[0].Meta, "100")
	if a.Dias[2].Vendido.Cmp(numeric.MustParse("400")) != 0 || a.Dias[2].Pedidos != 8 {
		t.Errorf("día 3 = %+v", a.Dias[2])
	}

	// Por día de la semana: sábado y domingo pesan doble. Diciembre 2026 empieza en martes y tiene
	// 4 sábados y 4 domingos: 39 partes; al día 10 van 12 (con el sábado 5 y el domingo 6).
	semana := &models.MetaVenta{Mes: "2026-12", Monto: numeric.MustParse("3900"),
		Pesos: &db.JSON[[]int]{V: []int{1, 1, 1, 1, 1, 2, 2}}}
	a = metas.Calcular(semana, vendido("1500"), diciembre, lima(10, 15, time.December, 2026))
	decimal(t, "meta a la fecha", a.MetaALaFecha, "1200")
	decimal(t, "ritmo", a.Ritmo, "125")
	decimal(t, "proyección", a.Proyeccion, "4875")
	decimal(t, "proyección %", a.ProyeccionCumplimiento, "125")
	decimal(t, "martes 1", a.Dias[0].Meta, "100")
	decimal(t, "sábado 5", a.Dias[4].Meta, "200")

	// Pasada la meta no falta nada.
	a = metas.Calcular(parejo, vendido("3500"), diciembre, lima(20, 9, time.December, 2026))
	decimal(t, "faltante", a.Faltante, "0")
	decimal(t, "por día", a.NecesarioPorDia, "0")

	// Mes cerrado: la proyección es lo vendido y no quedan días.
	a = metas.Calcular(parejo, vendido("2800"), diciembre, lima(5, 10, time.January, 2027))
	if a.DiasTranscurridos != 31 || a.DiasRestantes != 0 {
		t.Errorf("mes cerrado: %d/%d", a.DiasTranscurridos, a.DiasRestantes)
	}
	decimal(t, "proyección", a.Proyeccion, "2800")
	decimal(t, "faltante", a.Faltante, "300")
	decimal(t, "por día", a.NecesarioPorDia, "")

	// Mes que no empieza: todo el mes por delante.
	a = metas.Calcular(parejo, vendido("0"), diciembre, lima(20, 10, time.November, 2026))
	if a.DiasTranscurridos != 0 || a.DiasRestantes != 31 {
		t.Errorf("mes futuro: %d/%d", a.DiasTranscurridos, a.DiasRestantes)
	}
	decimal(t, "proyección", a.Proyeccion, "")
	decimal(t, "ritmo", a.Ritmo, "")
	decimal(t, "por día", a.NecesarioPorDia, "100")

	// Sin meta solo se proyecta al ritmo del promedio diario.
	a = metas.Calcular(nil, vendido("1000"), diciembre, lima(10, 15, time.December, 2026))
	decimal(t, "cumplimiento", a.Cumplimiento, "")
	decimal(t, "faltante", a.Faltante, "")
	decimal(t, "proyección", a.Proyeccion, "3100")
	if a.Dias[0].Meta != nil {
		t.Errorf("sin meta no hay meta del día: %v", a.Dias[0].Meta)
	}
}

func TestMetasDeVentaPorSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "meta.list", "meta.create", "meta.edit", "meta.delete")
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	client.TravelTo(lima(10, 15, time.December, 2026))
	caja := *crear(t, client, &models.Caja{SucursalID: centro.ID, UserID: admin.ID, Estado: models.CajaAbierta})
	pedidoCobrado(t, client, caja, admin.ID, "600", lima(2, 13, time.December, 2026))
	pedidoCobrado(t, client, caja, admin.ID, "400", lima(9, 21, time.December, 2026))
	pedidoCobrado(t, client, caja, admin.ID, "999", lima(30, 21, time.November, 2026))
	cajaNorte := *crear(t, client, &models.Caja{SucursalID: norte.ID, UserID: admin.ID, Estado: models.CajaAbierta})
	pedidoCobrado(t, client, cajaNorte, admin.ID, "2000", lima(5, 13, time.December, 2026))

	api := client.ActingAs(&admin)
	ruta := "/api/sucursales/" + itoa(centro.ID) + "/metas"
	meta := map[string]any{"mes": "2026-12", "monto": "3100", "ticket_objetivo": "45"}
	api.PostJSON(ruta, map[string]any{"mes": "2026-13", "monto": "100"}).AssertInvalidMessage("mes", "Elige un mes válido.")
	api.PostJSON(ruta, map[string]any{"mes": "2026-12", "monto": "0"}).AssertInvalidMessage("monto", "La meta debe ser mayor que 0.")
	api.PostJSON(ruta, map[string]any{"mes": "2026-12", "monto": "100", "pesos": []int{1, 2, 3}}).
		AssertInvalidMessage("pesos", "Pon un peso por cada día de la semana.")
	api.PostJSON(ruta, map[string]any{"mes": "2026-12", "monto": "100", "pesos": []int{0, 0, 0, 0, 0, 0, 0}}).
		AssertInvalidMessage("pesos", "Algún día de la semana tiene que pesar.")
	api.PostJSON(ruta, meta).AssertCreated().
		AssertJSONPath("data.monto", "3100.00").AssertJSONPath("data.ticket_objetivo", "45.00").AssertJSONPath("data.pesos", nil)
	api.PostJSON(ruta, meta).AssertInvalidMessage("mes", "Esta sucursal ya tiene meta para ese mes.")
	client.AssertDatabaseHas("metas_venta", db.Values{"sucursal_id": centro.ID, "mes": "2026-12", "monto": "3100.00", "user_id": admin.ID})

	// Lo vendido en diciembre (no lo de noviembre) frente a la meta, al 10 de diciembre.
	api.GetJSON("/api/sucursales/"+itoa(centro.ID)+"/avance-metas").AssertOK().
		AssertJSONPath("data.mes", "2026-12").
		AssertJSONPath("data.vendido", "1000.00").
		AssertJSONPath("data.pedidos", 2).
		AssertJSONPath("data.ticket", "500.00").
		AssertJSONPath("data.cumplimiento", "32.26").
		AssertJSONPath("data.meta_a_la_fecha", "1000.00").
		AssertJSONPath("data.proyeccion", "3100.00").
		AssertJSONPath("data.dias_restantes", 22).
		AssertJSONPath("data.necesario_por_dia", "95.45").
		AssertJSONPath("data.dias.1.vendido", "600.00").
		AssertJSONPath("data.dias.1.meta", "100.00")
	api.GetJSON("/api/sucursales/"+itoa(centro.ID)+"/avance-metas?mes=2026-11").AssertOK().
		AssertJSONPath("data.vendido", "999.00").AssertJSONPath("data.meta", nil).AssertJSONPath("data.cumplimiento", nil)
	api.GetJSON("/api/sucursales/" + itoa(centro.ID) + "/avance-metas?mes=2026-13").AssertInvalid("mes")

	// El ranking: primero quien más cumple; sin meta, al final aunque venda más.
	api.GetJSON("/api/avance-metas?mes=2026-12").AssertOK().AssertJSONCount("data", 2).
		AssertJSONPath("data.0.sucursal_id", centro.ID).
		AssertJSONPath("data.1.sucursal_id", norte.ID).AssertJSONPath("data.1.cumplimiento", nil)
	api.PostJSON("/api/sucursales/"+itoa(norte.ID)+"/metas", map[string]any{"mes": "2026-12", "monto": "4000"}).AssertCreated()
	api.GetJSON("/api/avance-metas?mes=2026-12").AssertOK().
		AssertJSONPath("data.0.sucursal_id", norte.ID).AssertJSONPath("data.0.cumplimiento", "50.00")

	// Editar: por día de la semana.
	metasCentro := api.GetJSON(ruta).AssertOK().AssertJSONCount("data", 1).JSON[struct {
		Data []models.MetaVenta `json:"data"`
	}]()
	editar := "/api/metas/" + itoa(metasCentro.Data[0].ID)
	api.PutJSON(editar, map[string]any{"mes": "2026-12", "monto": "3900", "pesos": []int{1, 1, 1, 1, 1, 2, 2}}).AssertOK().
		AssertJSONPath("data.pesos.0", 1).AssertJSONPath("data.pesos.6", 2).AssertJSONPath("data.ticket_objetivo", nil)
	api.GetJSON("/api/sucursales/"+itoa(centro.ID)+"/avance-metas").AssertOK().
		AssertJSONPath("data.meta_a_la_fecha", "1200.00").AssertJSONPath("data.dias.4.meta", "200.00")
	api.PutJSON(editar, map[string]any{"mes": "2026-12", "monto": "3900"}).AssertOK().AssertJSONPath("data.pesos", nil)

	// La web: la pantalla y guardar desde ella.
	pagina := "/sucursales/" + itoa(centro.ID) + "/metas"
	client.ActingAs(&admin).Get(pagina).AssertOK().AssertInertia("Metas/Index").
		AssertProp("mes", "2026-12").AssertProp("avance.vendido", "1000.00").AssertProp("food_cost.objetivo", "35.00")
	client.ActingAs(&admin).From(pagina).PostJSON(pagina, map[string]any{"mes": "2027-01", "monto": "5000"}).AssertRedirect(pagina)
	client.AssertDatabaseHas("metas_venta", db.Values{"sucursal_id": centro.ID, "mes": "2027-01"})

	api.DeleteJSON(editar).AssertNoContent()
	client.AssertDatabaseMissing("metas_venta", db.Values{"id": metasCentro.Data[0].ID})
}

func TestMetasPidenPermisoYSonDeLaSucursal(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	lector := userWithRole(t, client, models.RoleAdmin, "meta.list")
	encargado := userWithRole(t, client, "Encargado", "meta.list", "meta.edit", "meta.delete")
	actualizar(t, client, "users", encargado.ID, db.Values{"sucursal_id": otra.ID})
	encargado.SucursalID = &otra.ID
	meta := crear(t, client, &models.MetaVenta{SucursalID: sucursal.ID, Mes: "2026-12", Monto: numeric.MustParse("1000")})
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/metas"

	client.ActingAs(&lector).GetJSON(ruta).AssertOK().AssertJSONCount("data", 1)
	client.ActingAs(&lector).PostJSON(ruta, map[string]any{"mes": "2027-01", "monto": "10"}).AssertForbidden()
	client.ActingAs(&lector).DeleteJSON("/api/metas/" + itoa(meta.ID)).AssertForbidden()
	client.ActingAs(&encargado).PutJSON("/api/metas/"+itoa(meta.ID), map[string]any{"mes": "2026-12", "monto": "10"}).AssertNotFound()
	client.ActingAs(&encargado).GetJSON("/api/avance-metas").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.sucursal_id", otra.ID)
}
