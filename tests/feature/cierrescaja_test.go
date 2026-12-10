package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// abiertaHace mueve la apertura (y el cierre, si lo tiene) de una caja unos días atrás.
func abiertaHace(t *testing.T, client *laraveltest.Client, caja models.Caja, dias int) {
	t.Helper()
	valores := db.Values{"created_at": caja.CreatedAt.AddDate(0, 0, -dias)}
	if caja.CerradaEn != nil {
		valores["cerrada_en"] = caja.CerradaEn.AddDate(0, 0, -dias)
	}
	if _, err := model.Query[models.Caja]().WhereEq("id", caja.ID).Update(client.Context(), valores); err != nil {
		t.Fatal(err)
	}
}

func cajaCerrada(t *testing.T, client *laraveltest.Client, sucursalID, userID int64, esperado, contado string) models.Caja {
	t.Helper()
	e, c, ahora := numeric.MustParse(esperado), numeric.MustParse(contado), time.Now()
	caja := models.Caja{SucursalID: sucursalID, UserID: userID, Estado: models.CajaCerrada, MontoEsperado: &e,
		MontoContado: &c, FondoSiguiente: &c, CerradaEn: &ahora, CerradaPor: &userID}
	if err := model.Create(client.Context(), &caja); err != nil {
		t.Fatal(err)
	}

	return caja
}

func TestCierresDeCajaListaFiltraDetallaEImprime(t *testing.T) {
	client := tests.New(t)
	permisos := []string{"caja.list", "caja.abrir", "caja.cerrar", "caja.movimiento", "pedido.cobrar"}
	ana := userWithRole(t, client, models.RoleCajero, permisos...)
	beto := userWithRole(t, client, models.RoleCajero, permisos...)
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	ctx := client.Context()
	abrir := "/api/sucursales/" + itoa(centro.ID) + "/caja"

	// Turno de Ana: 100 de fondo, cobra 30 en efectivo y 20 por Yape, paga 10 de hielo.
	// Debe haber 120; cuenta 118 por billetes y monedas, deja 50 y manda 68 a la bóveda.
	conAna := client.ActingAs(&ana)
	conAna.PostJSON(abrir, map[string]any{"monto_inicial": "100"}).AssertCreated()
	primera := ultimaCaja(t, client, centro.ID)
	conAna.PostJSON(pedidoPorCobrar(t, client, centro.ID, ana.ID, "50"), map[string]any{"pagos": []map[string]any{
		{"metodo": "efectivo", "monto": "30"}, {"metodo": "yape", "monto": "20"},
	}}).AssertOK()
	conAna.PostJSON("/api/cajas/"+itoa(primera.ID)+"/movimientos",
		map[string]any{"tipo": "egreso", "monto": "10", "concepto": "Hielo"}).AssertCreated()
	conAna.PostJSON("/api/cajas/"+itoa(primera.ID)+"/cierre", map[string]any{
		"monto_contado": "118", "fondo": "50", "nota": "Faltó sencillo",
		"arqueo": []map[string]any{
			{"denominacion": "100", "cantidad": 1}, {"denominacion": "10", "cantidad": 1},
			{"denominacion": "5", "cantidad": 1}, {"denominacion": "2", "cantidad": 1}, {"denominacion": "1", "cantidad": 1},
		},
	}).AssertOK()
	abiertaHace(t, client, ultimaCaja(t, client, centro.ID), 3)

	// Turno de Beto: abre con los 50 que quedaron y cierra cuadrando. Luego Ana abre otro, que sigue abierto.
	conBeto := client.ActingAs(&beto)
	conBeto.PostJSON(abrir, map[string]any{"monto_inicial": "50"}).AssertCreated()
	segunda := ultimaCaja(t, client, centro.ID)
	conBeto.PostJSON("/api/cajas/"+itoa(segunda.ID)+"/cierre", map[string]any{"monto_contado": "50", "fondo": "50"}).AssertOK()
	conAna.PostJSON(abrir, map[string]any{"monto_inicial": "50"}).AssertCreated()
	abierta := ultimaCaja(t, client, centro.ID)

	// Un cierre viejo (fuera de los últimos 7 días) y uno de otra sucursal.
	vieja := cajaCerrada(t, client, centro.ID, beto.ID, "80", "85")
	abiertaHace(t, client, vieja, 10)
	cajaCerrada(t, client, norte.ID, beto.ID, "40", "40")

	// Por defecto, los últimos 7 días de la sucursal: el abierto primero.
	lista := "/sucursales/" + itoa(centro.ID) + "/cierres-caja"
	conAna.Get(lista).AssertOK().AssertInertia("CierresCaja/Index").
		AssertProp("cierres.0.id", abierta.ID).AssertProp("cierres.0.estado", "abierta").
		AssertProp("cierres.1.id", segunda.ID).AssertProp("cierres.1.diferencia", "0.00").
		AssertProp("cierres.2.id", primera.ID).AssertProp("cierres.2.ventas", "50.00").
		AssertProp("cierres.2.diferencia", "-2.00").AssertProp("cierres.2.a_boveda", "68.00").
		AssertProp("cierres.2.cerrador.name", ana.Name).
		AssertPropMissing("cierres.3").
		AssertProp("resumen.turnos", 3).AssertProp("resumen.ventas", "50.00").
		AssertProp("resumen.faltantes", "2.00").AssertProp("resumen.a_boveda", "68.00").
		AssertProp("por_dia.0.turnos", 2).AssertProp("por_dia.1.turnos", 1).AssertProp("por_dia.1.faltantes", "2.00").
		AssertPropMissing("por_dia.2").
		AssertPropMissing("cajeros.2")
	conAna.Get("/cierres-caja").AssertRedirect(lista)

	// Filtros: periodo, cajero y solo los que no cuadraron.
	hace := func(dias int) string { return models.Ahora().AddDate(0, 0, -dias).Format("2006-01-02") }
	conAna.Get(lista+"?desde="+hace(12)+"&hasta="+hace(0)).AssertOK().
		AssertProp("resumen.turnos", 4).AssertProp("resumen.sobrantes", "5.00").AssertProp("cierres.3.id", vieja.ID)
	conAna.Get(lista+"?cajero="+itoa(beto.ID)).AssertOK().
		AssertProp("cierres.0.id", segunda.ID).AssertPropMissing("cierres.1")
	conAna.Get(lista+"?diferencia=true&desde="+hace(12)).AssertOK().
		AssertProp("cierres.0.id", primera.ID).AssertProp("cierres.1.id", vieja.ID).AssertPropMissing("cierres.2").
		AssertProp("resumen.faltantes", "2.00").AssertProp("resumen.sobrantes", "5.00")

	// La API: mismos filtros, detalle con lo cobrado por método, arqueo y bóveda, y el PDF.
	conAna.GetJSON("/api"+lista+"?diferencia=true").AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.id", primera.ID).
		AssertJSONPath("resumen.faltantes", "2.00").AssertJSONCount("por_dia", 1).AssertJSONCount("cajeros", 2)
	cierre := "/cajas/" + itoa(primera.ID) + "/cierre"
	conAna.GetJSON("/api"+cierre).AssertOK().
		AssertJSONPath("data.resumen.por_metodo.efectivo", "30.00").
		AssertJSONPath("data.resumen.por_metodo.yape", "20.00").
		AssertJSONPath("data.resumen.efectivo_esperado", "120.00").
		AssertJSONCount("data.caja.arqueo", 5).AssertJSONPath("data.caja.arqueo.0.cantidad", 1).
		AssertJSONPath("data.caja.nota", "Faltó sencillo").
		AssertJSONPath("data.movimientos.0.concepto", "Hielo").
		AssertJSONPath("data.boveda.0.origen", "cierre").AssertJSONPath("data.boveda.0.monto", "68.00").
		AssertJSONPath("data.caja.sucursal.id", centro.ID)
	conAna.GetJSON(cierre).AssertOK().AssertJSONPath("data.caja.fondo_siguiente", "50.00")
	conAna.GetJSON("/api/cajas/" + itoa(abierta.ID) + "/cierre").AssertNotFound()

	for _, formato := range []string{"ticket", "a4"} {
		conAna.Get(cierre+"/archivos/"+formato).AssertOK().AssertHeader("Content-Type", "application/pdf")
		conAna.Get("/api"+cierre+"/archivos/"+formato).AssertOK().AssertHeader("Content-Type", "application/pdf")
	}
	conAna.Get(cierre + "/archivos/xml").AssertNotFound()
	conAna.Get("/cajas/" + itoa(abierta.ID) + "/cierre/archivos/a4").AssertNotFound()

	// Quien tiene sucursal fija solo ve la suya.
	if _, err := model.Query[models.User]().WhereEq("id", beto.ID).Update(ctx, db.Values{"sucursal_id": norte.ID}); err != nil {
		t.Fatal(err)
	}
	beto.SucursalID = &norte.ID
	conBeto = client.ActingAs(&beto)
	conBeto.Get(lista).AssertNotFound()
	conBeto.GetJSON("/api" + lista).AssertNotFound()
	conBeto.GetJSON("/api" + cierre).AssertNotFound()
	conBeto.Get(cierre + "/archivos/ticket").AssertNotFound()
	conBeto.Get("/cierres-caja").AssertRedirect("/sucursales/" + itoa(norte.ID) + "/cierres-caja")
	conBeto.Get("/sucursales/"+itoa(norte.ID)+"/cierres-caja").AssertOK().
		AssertProp("resumen.turnos", 1).AssertPropMissing("cierres.1")
}

func TestCierresDeCajaPidenVerCaja(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list")
	sucursal := client.Create(factories.Sucursal)
	caja := cajaCerrada(t, client, sucursal.ID, mesero.ID, "10", "10")
	web := client.ActingAs(&mesero)

	web.Get("/cierres-caja").AssertForbidden()
	web.Get("/sucursales/" + itoa(sucursal.ID) + "/cierres-caja").AssertForbidden()
	web.GetJSON("/api/sucursales/" + itoa(sucursal.ID) + "/cierres-caja").AssertForbidden()
	web.GetJSON("/api/cajas/" + itoa(caja.ID) + "/cierre").AssertForbidden()
	web.Get("/cajas/" + itoa(caja.ID) + "/cierre/archivos/a4").AssertForbidden()
}
