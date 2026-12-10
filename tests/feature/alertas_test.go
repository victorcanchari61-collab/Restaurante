package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/alertas"
	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// alertasDe pide las alertas del usuario a la API y las devuelve por "tipo@sucursal".
func alertasDe(t *testing.T, client *laraveltest.Client, user models.User) map[string]alertas.Alerta {
	t.Helper()
	body := client.ActingAs(&user).GetJSON("/api/alertas").AssertOK().JSON[struct {
		Data []alertas.Alerta `json:"data"`
	}]()

	porClave := map[string]alertas.Alerta{}
	for _, a := range body.Data {
		clave := a.Tipo
		if a.SucursalID != nil {
			clave += "@" + itoa(*a.SucursalID)
		}
		porClave[clave] = a
	}

	return porClave
}

func crear[T any](t *testing.T, client *laraveltest.Client, m *T) *T {
	t.Helper()
	if err := model.Create(client.Context(), m); err != nil {
		t.Fatal(err)
	}

	return m
}

// envejecer cambia cuándo se creó la fila, para simular que lleva tiempo así.
func envejecer(t *testing.T, client *laraveltest.Client, tabla string, id int64, hace time.Duration) {
	t.Helper()
	_, err := db.Table(tabla).WhereEq("id", id).Update(client.Context(), db.Values{"created_at": time.Now().Add(-hace)})
	if err != nil {
		t.Fatal(err)
	}
}

func enDias(n int) *date.Date {
	d := date.Of(models.Ahora()).AddDays(n)
	return &d
}

func TestAlertasDeStockBajoYLotes(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	almacenero := userWithRole(t, client, models.RoleAdmin, "stock.list")

	insumo := func(nombre, minimo string, activo bool) models.Insumo {
		i := crear(t, client, &models.Insumo{Nombre: nombre, Categoria: "cocina", Unidad: "kg",
			StockMinimo: numeric.MustParse(minimo), Activo: activo})
		asignar(t, client, catalogo.Insumos, sucursal.ID, i.ID)
		return *i
	}
	stock := func(i models.Insumo, cantidad string) {
		crear(t, client, &models.InsumoStock{InsumoID: i.ID, SucursalID: sucursal.ID, Cantidad: numeric.MustParse(cantidad)})
	}
	arroz, pollo := insumo("Arroz", "5", true), insumo("Pollo", "2", true)
	stock(arroz, "5")
	stock(pollo, "10")
	stock(insumo("Sal", "0", true), "0")
	stock(insumo("Viejo", "3", false), "0")
	// Sin fila de stock en la sucursal cuenta como cero.
	insumo("Aceite", "1", true)
	// Uno que la sucursal no usa no avisa, aunque no tenga stock en ella.
	crear(t, client, &models.Insumo{Nombre: "Pescado", Categoria: "cocina", Unidad: "kg",
		StockMinimo: numeric.MustParse("4"), Activo: true})

	lote := func(vence *date.Date, cantidad string) {
		crear(t, client, &models.InsumoLote{InsumoID: pollo.ID, SucursalID: sucursal.ID, VenceEn: vence,
			CantidadInicial: numeric.MustParse("5"), Cantidad: numeric.MustParse(cantidad)})
	}
	lote(enDias(-1), "2")
	lote(enDias(-5), "0")
	lote(enDias(models.DiasPorVencer), "1")
	lote(enDias(0), "1")
	lote(enDias(10), "1")
	lote(nil, "1")

	lista := alertasDe(t, client, almacenero)
	clave := "@" + itoa(sucursal.ID)
	if a := lista[alertas.StockBajo+clave]; a.Cantidad != 2 || a.Severidad != alertas.Advertencia ||
		a.Link != "/sucursales/"+itoa(sucursal.ID)+"/stock" || a.Sucursal == nil || *a.Sucursal != sucursal.Nombre {
		t.Errorf("stock bajo = %+v", a)
	}
	if a := lista[alertas.LotesVencidos+clave]; a.Cantidad != 1 || a.Severidad != alertas.Critica {
		t.Errorf("lotes vencidos = %+v", a)
	}
	if a := lista[alertas.LotesPorVencer+clave]; a.Cantidad != 2 || a.Severidad != alertas.Advertencia {
		t.Errorf("lotes por vencer = %+v", a)
	}
	if len(lista) != 3 {
		t.Errorf("se esperaban 3 alertas, hay %d: %+v", len(lista), lista)
	}

	// La web trae las mismas alertas en la campana y los lotes en el número del menú.
	client.ActingAs(&almacenero).Get("/dashboard").AssertOK().
		AssertProp("avisos", map[string]int{"/lotes": 3}).
		AssertProp("alertas.0.tipo", alertas.LotesVencidos)

	// Sin permiso de stock no ve ninguna.
	cajero := userWithRole(t, client, "Cajero", "caja.list")
	if lista := alertasDe(t, client, cajero); len(lista) != 0 {
		t.Errorf("el cajero no debería ver alertas de stock: %+v", lista)
	}
}

func TestAlertasSoloDeLasSucursalesDelUsuario(t *testing.T) {
	client := tests.New(t)
	centro, norte := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	cerrada := client.Create(factories.Sucursal, func(s *models.Sucursal) { s.Activo = false })
	gerente := userWithRole(t, client, models.RoleAdmin, "caja.list")
	encargado := userWithRole(t, client, "Encargado", "caja.list")
	if _, err := model.Query[models.User]().WhereEq("id", encargado.ID).Update(client.Context(), db.Values{"sucursal_id": norte.ID}); err != nil {
		t.Fatal(err)
	}
	encargado.SucursalID = &norte.ID

	for _, s := range []models.Sucursal{centro, norte, cerrada} {
		caja := crear(t, client, &models.Caja{SucursalID: s.ID, UserID: gerente.ID, Estado: models.CajaAbierta})
		envejecer(t, client, "cajas", caja.ID, 48*time.Hour)
	}

	lista := alertasDe(t, client, gerente)
	if len(lista) != 2 || lista[alertas.CajaSinCerrar+"@"+itoa(centro.ID)].Cantidad != 1 ||
		lista[alertas.CajaSinCerrar+"@"+itoa(norte.ID)].Cantidad != 1 {
		t.Errorf("sin sucursal fija ve todas las activas: %+v", lista)
	}

	lista = alertasDe(t, client, encargado)
	if len(lista) != 1 || lista[alertas.CajaSinCerrar+"@"+itoa(norte.ID)].Cantidad != 1 {
		t.Errorf("con sucursal fija ve solo la suya: %+v", lista)
	}
}

func TestAlertaDeCajaAbiertaDeUnDiaAnterior(t *testing.T) {
	client := tests.New(t)
	sucursal, otra := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	cajero := userWithRole(t, client, "Cajero", "caja.list")

	vieja := crear(t, client, &models.Caja{SucursalID: sucursal.ID, UserID: cajero.ID, Estado: models.CajaAbierta})
	envejecer(t, client, "cajas", vieja.ID, 30*time.Hour)
	crear(t, client, &models.Caja{SucursalID: otra.ID, UserID: cajero.ID, Estado: models.CajaAbierta})
	cerrada := crear(t, client, &models.Caja{SucursalID: otra.ID, UserID: cajero.ID, Estado: models.CajaCerrada})
	envejecer(t, client, "cajas", cerrada.ID, 72*time.Hour)

	lista := alertasDe(t, client, cajero)
	a := lista[alertas.CajaSinCerrar+"@"+itoa(sucursal.ID)]
	if len(lista) != 1 || a.Severidad != alertas.Critica || a.Link != "/sucursales/"+itoa(sucursal.ID)+"/caja" {
		t.Errorf("caja sin cerrar = %+v", lista)
	}

	sinPermiso := userWithRole(t, client, "Mozo", "pedido.list")
	if lista := alertasDe(t, client, sinPermiso); len(lista) != 0 {
		t.Errorf("sin caja.list no ve la caja: %+v", lista)
	}
}

func TestAlertasDeCuentasPorCobrarYPorPagar(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	tesorero := userWithRole(t, client, models.RoleAdmin, "porcobrar.list", "porpagar.list")
	cliente := crear(t, client, &models.Cliente{TipoDoc: "otro", Nombre: "Ana", Activo: true})

	cuenta := func(vence *date.Date, estado string) {
		crear(t, client, &models.CuentaPorCobrar{SucursalID: sucursal.ID, ClienteID: cliente.ID, Fecha: *enDias(-30),
			VenceEn: *vence, Monto: numeric.MustParse("100"), Estado: estado})
	}
	cuenta(enDias(-1), models.PorCobrarPendiente)
	cuenta(enDias(-9), models.PorCobrarPendiente)
	cuenta(enDias(-1), models.PorCobrarPagada)
	cuenta(enDias(0), models.PorCobrarPendiente)

	compra := func(vence *date.Date, total, pagado, estado string) {
		crear(t, client, &models.Compra{SucursalID: sucursal.ID, TipoDoc: "factura", Fecha: *enDias(-30),
			Condicion: models.CompraCredito, VenceEn: vence, Total: numeric.MustParse(total),
			Pagado: numeric.MustParse(pagado), Estado: estado})
	}
	compra(enDias(-2), "100", "40", models.CompraRegistrada)
	compra(enDias(-2), "100", "100", models.CompraRegistrada)
	compra(enDias(-2), "100", "0", models.CompraAnulada)
	compra(enDias(0), "100", "0", models.CompraRegistrada)
	compra(enDias(alertas.DiasPorPagar), "100", "0", models.CompraRegistrada)
	compra(enDias(alertas.DiasPorPagar+1), "100", "0", models.CompraRegistrada)
	compra(nil, "100", "0", models.CompraRegistrada)

	clave := "@" + itoa(sucursal.ID)
	lista := alertasDe(t, client, tesorero)
	if a := lista[alertas.PorCobrarVencidas+clave]; a.Cantidad != 2 || a.Severidad != alertas.Advertencia || a.Link != "/cuentas-por-cobrar" {
		t.Errorf("por cobrar vencidas = %+v", a)
	}
	if a := lista[alertas.PorPagarVencidas+clave]; a.Cantidad != 1 || a.Severidad != alertas.Critica || a.Link != "/cuentas-por-pagar" {
		t.Errorf("por pagar vencidas = %+v", a)
	}
	if a := lista[alertas.PorPagarPorVencer+clave]; a.Cantidad != 2 || a.Severidad != alertas.Advertencia {
		t.Errorf("por pagar por vencer = %+v", a)
	}
	if len(lista) != 3 {
		t.Errorf("se esperaban 3 alertas: %+v", lista)
	}

	soloCobra := userWithRole(t, client, "Cobrador", "porcobrar.list")
	if lista := alertasDe(t, client, soloCobra); len(lista) != 1 || lista[alertas.PorCobrarVencidas+clave].Cantidad != 2 {
		t.Errorf("sin porpagar.list solo ve lo por cobrar: %+v", lista)
	}
}

func TestAlertaDeRequerimientosQueEsperanAlUsuario(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	gerente := userWithRole(t, client, models.RoleAdmin, "requerimiento.list", "requerimiento.aprobar")
	solicitante := userWithRole(t, client, "Cocinero", "requerimiento.list", "requerimiento.create")

	for _, estado := range []string{models.RequerimientoPorAprobar, models.RequerimientoPorAprobar,
		models.RequerimientoPendiente, models.RequerimientoAprobado} {
		crear(t, client, &models.Requerimiento{SucursalID: sucursal.ID, UserID: solicitante.ID, Estado: estado,
			Prioridad: models.PrioridadNormal})
	}

	lista := alertasDe(t, client, gerente)
	if a := lista[alertas.Requerimientos+"@"+itoa(sucursal.ID)]; len(lista) != 1 || a.Cantidad != 2 || a.Severidad != alertas.Info ||
		a.Link != "/sucursales/"+itoa(sucursal.ID)+"/requerimientos" {
		t.Errorf("requerimientos = %+v", lista)
	}
	client.ActingAs(&gerente).Get("/dashboard").AssertOK().AssertProp("avisos", map[string]int{"/requerimientos": 2})

	if lista := alertasDe(t, client, solicitante); len(lista) != 0 {
		t.Errorf("quien solo pide no tiene requerimientos por resolver: %+v", lista)
	}
}

func TestAlertaDeTomaEnCursoHaceMasDeUnDia(t *testing.T) {
	client := tests.New(t)
	sucursal, otra := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	almacenero := userWithRole(t, client, models.RoleAdmin, "toma.list")

	toma := func(s models.Sucursal, estado string, hace time.Duration) {
		creada := crear(t, client, &models.TomaInventario{SucursalID: s.ID, Fecha: *enDias(0), Responsable: "Luis", Estado: estado})
		envejecer(t, client, "tomas_inventario", creada.ID, hace)
	}
	toma(sucursal, models.TomaEnCurso, 26*time.Hour)
	toma(sucursal, models.TomaCerrada, 72*time.Hour)
	toma(otra, models.TomaEnCurso, 2*time.Hour)

	lista := alertasDe(t, client, almacenero)
	if a := lista[alertas.TomaEnCurso+"@"+itoa(sucursal.ID)]; len(lista) != 1 || a.Cantidad != 1 || a.Severidad != alertas.Advertencia {
		t.Errorf("toma en curso = %+v", lista)
	}
}

func TestAlertasDeComprobantesSinEnviarORechazados(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	cajero := userWithRole(t, client, "Cajero", "comprobante.list")
	numero := 0

	comprobante := func(estado string, emitido time.Time) *models.Comprobante {
		numero++
		return crear(t, client, &models.Comprobante{SucursalID: sucursal.ID, UserID: cajero.ID, Tipo: models.TipoBoleta,
			Serie: "B001", Numero: numero, Entorno: "beta", EmitidoEn: emitido, Moneda: "PEN", ClienteTipoDoc: "0",
			ClienteNumDoc: "-", ClienteNombre: "Varios", Total: numeric.MustParse("10"), Estado: estado})
	}
	ahora := time.Now()
	comprobante(models.ComprobantePendiente, ahora)
	comprobante(models.ComprobanteError, ahora)
	comprobante(models.ComprobanteEnviando, ahora)
	colgado := comprobante(models.ComprobanteEnviando, ahora)
	if _, err := db.Table("comprobantes").WhereEq("id", colgado.ID).
		Update(client.Context(), db.Values{"updated_at": ahora.Add(-5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	comprobante(models.ComprobanteAceptado, ahora)
	comprobante(models.ComprobanteRechazado, ahora.AddDate(0, 0, -1))
	comprobante(models.ComprobanteRechazado, ahora.AddDate(0, 0, -(alertas.DiasRechazados+1)))

	clave := "@" + itoa(sucursal.ID)
	lista := alertasDe(t, client, cajero)
	if a := lista[alertas.ComprobantesPendientes+clave]; a.Cantidad != 3 || a.Severidad != alertas.Advertencia ||
		a.Link != "/sucursales/"+itoa(sucursal.ID)+"/comprobantes" {
		t.Errorf("comprobantes pendientes = %+v", a)
	}
	if a := lista[alertas.ComprobantesRechazados+clave]; a.Cantidad != 1 || a.Severidad != alertas.Critica {
		t.Errorf("comprobantes rechazados = %+v", a)
	}
	if len(lista) != 2 {
		t.Errorf("se esperaban 2 alertas: %+v", lista)
	}
}

func TestAlertasDeGuiasSinRespuestaORechazadas(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	almacenero := userWithRole(t, client, "Almacenero", "guia.list")
	sinPermiso := userWithRole(t, client, "Mozo", "pedido.list")

	guia := func(estado string, emitida time.Time) *models.Guia {
		return crear(t, client, &models.Guia{SucursalID: sucursal.ID, UserID: almacenero.ID, Estado: estado, EmitidaEn: &emitida,
			TrasladoEn: date.Of(emitida), Motivo: models.MotivoOtros, Modalidad: models.TransportePrivado,
			PesoBruto: numeric.MustParse("1"), PesoUnidad: "KGM", PartidaUbigeo: "150122", PartidaDireccion: "A",
			LlegadaUbigeo: "150101", LlegadaDireccion: "B", DestinatarioTipoDoc: "1", DestinatarioNumDoc: "12345678",
			DestinatarioNombre: "Ana"})
	}
	ahora := time.Now()
	guia(models.GuiaBorrador, ahora)
	guia(models.GuiaPendiente, ahora)
	guia(models.GuiaError, ahora)
	guia(models.GuiaEnviada, ahora)
	guia(models.GuiaEnviando, ahora)
	colgada := guia(models.GuiaEnviando, ahora)
	if _, err := db.Table("guias").WhereEq("id", colgada.ID).
		Update(client.Context(), db.Values{"updated_at": ahora.Add(-5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	guia(models.GuiaAceptada, ahora)
	guia(models.GuiaAnulada, ahora)
	guia(models.GuiaRechazada, ahora.AddDate(0, 0, -1))
	guia(models.GuiaRechazada, ahora.AddDate(0, 0, -(alertas.DiasRechazados+1)))

	clave := "@" + itoa(sucursal.ID)
	lista := alertasDe(t, client, almacenero)
	if a := lista[alertas.GuiasPendientes+clave]; a.Cantidad != 4 || a.Severidad != alertas.Advertencia ||
		a.Link != "/sucursales/"+itoa(sucursal.ID)+"/guias" {
		t.Errorf("guías pendientes = %+v", a)
	}
	if a := lista[alertas.GuiasRechazadas+clave]; a.Cantidad != 1 || a.Severidad != alertas.Critica {
		t.Errorf("guías rechazadas = %+v", a)
	}
	if len(lista) != 2 {
		t.Errorf("se esperaban 2 alertas: %+v", lista)
	}
	if len(alertasDe(t, client, sinPermiso)) != 0 {
		t.Error("sin guia.list no ve las alertas de guías")
	}
}

func TestAlertaDeCertificadoDigital(t *testing.T) {
	client := tests.New(t)
	contador := userWithRole(t, client, models.RoleAdmin, "facturacion.config")
	emisor := crear(t, client, &models.Emisor{RUC: "20123456789", RazonSocial: "Platyum SAC", Direccion: "Av. Lima 123",
		Ubigeo: "150101", Departamento: "Lima", Provincia: "Lima", Distrito: "Lima", TasaIGV: numeric.MustParse("18"),
		Entorno: "beta"})
	vence := func(hace time.Duration) {
		if _, err := db.Table("emisores").WhereEq("id", emisor.ID).
			Update(client.Context(), db.Values{"certificado_vence": time.Now().Add(hace)}); err != nil {
			t.Fatal(err)
		}
	}

	if lista := alertasDe(t, client, contador); len(lista) != 0 {
		t.Errorf("sin certificado no hay alerta: %+v", lista)
	}

	vence(60 * 24 * time.Hour)
	if lista := alertasDe(t, client, contador); len(lista) != 0 {
		t.Errorf("lejos de vencer no avisa: %+v", lista)
	}

	vence(10*24*time.Hour - time.Hour)
	a := alertasDe(t, client, contador)[alertas.Certificado]
	if a.Severidad != alertas.Advertencia || a.Titulo != "Certificado digital por vencer" || a.SucursalID != nil || a.Link != "/facturacion" {
		t.Errorf("certificado por vencer = %+v", a)
	}

	vence(-time.Hour)
	if a := alertasDe(t, client, contador)[alertas.Certificado]; a.Severidad != alertas.Critica {
		t.Errorf("certificado vencido = %+v", a)
	}

	otro := userWithRole(t, client, "Cajero", "comprobante.list")
	if lista := alertasDe(t, client, otro); len(lista) != 0 {
		t.Errorf("sin facturacion.config no ve el certificado: %+v", lista)
	}
}

func TestAlertasCriticasPrimeroYApiProtegida(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	admin := userWithRole(t, client, models.RoleSuperAdmin)

	insumo := crear(t, client, &models.Insumo{Nombre: "Arroz", Categoria: "cocina", Unidad: "kg",
		StockMinimo: numeric.MustParse("1"), Activo: true})
	asignar(t, client, catalogo.Insumos, sucursal.ID, insumo.ID)
	crear(t, client, &models.InsumoLote{InsumoID: insumo.ID, SucursalID: sucursal.ID, VenceEn: enDias(-1),
		CantidadInicial: numeric.MustParse("1"), Cantidad: numeric.MustParse("1")})

	client.ActingAs(&admin).GetJSON("/api/alertas").AssertOK().
		AssertJSONPath("data.0.severidad", alertas.Critica).
		AssertJSONPath("data.0.tipo", alertas.LotesVencidos).
		AssertJSONPath("data.1.tipo", alertas.StockBajo).
		AssertJSONPath("data.1.sucursal", sucursal.Nombre)

	tests.New(t).GetJSON("/api/alertas").AssertUnauthorized()
}
