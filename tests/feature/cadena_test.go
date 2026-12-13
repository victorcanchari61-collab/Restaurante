package feature_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/catalogo"
	"app/database/factories"
	"app/handlers/cadena"
	"app/handlers/metas"
	"app/models"
	"app/tests"
)

// alMediodia es ese día a las 12:00 en Lima.
func alMediodia(d date.Date) time.Time {
	return d.In(models.Lima).Add(12 * time.Hour)
}

func TestPanelDeLaCadenaSumaCadaSucursalConSuModulo(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "cadena.list")
	ctx := client.Context()
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	hoy := date.Of(metas.Hoy(ctx))
	ayer := hoy.AddDays(-1)

	// Ventas: dos cuentas en mesa (4 comensales), una para llevar con promoción y platos por canal.
	caja := *crear(t, client, &models.Caja{SucursalID: centro.ID, UserID: admin.ID, Estado: models.CajaAbierta})
	seiscientos := pedidoCobrado(t, client, caja, admin.ID, "600", alMediodia(hoy))
	cuatrocientos := pedidoCobrado(t, client, caja, admin.ID, "400", alMediodia(hoy))
	cobrado := alMediodia(hoy)
	llevar := crear(t, client, &models.Pedido{
		SucursalID: centro.ID, UserID: admin.ID, Tipo: models.PedidoParaLlevar, Estado: models.PedidoPagado, Rondas: 1,
		Total: numeric.MustParse("100"), Descuento: numeric.MustParse("10"), PromocionDescuento: numeric.MustParse("10"),
		CajaID: &caja.ID, CobradoEn: &cobrado,
	})
	categoria := crearCategoria(t, client, centro.ID, "Fondos")
	insumo := insumoConCosto(t, client, "Pollo", "kg", "4")
	plato := platoConPrecio(t, client, categoria.ID, "Pollo a la brasa", "11.80", lleva(insumo, "1"))
	qr := models.CanalQR
	crear(t, client, &models.PedidoItem{PedidoID: llevar.ID, ProductoID: plato.ID, Nombre: plato.Nombre,
		Precio: numeric.MustParse("50"), Cantidad: 2, Ronda: 1, Estado: models.ItemEntregado})
	crear(t, client, &models.PedidoItem{PedidoID: seiscientos.ID, ProductoID: plato.ID, Nombre: plato.Nombre,
		Precio: numeric.MustParse("30"), Cantidad: 1, Ronda: 1, Estado: models.ItemEntregado, Canal: &qr})
	crear(t, client, &models.PedidoItem{PedidoID: seiscientos.ID, ProductoID: plato.ID, Nombre: plato.Nombre,
		Precio: numeric.MustParse("99"), Cantidad: 1, Ronda: 1, Estado: models.ItemAnulado})
	if _, err := model.Query[models.Sucursal]().WhereEq("id", centro.ID).Update(ctx, db.Values{"food_cost_objetivo": "30"}); err != nil {
		t.Fatal(err)
	}

	// Caja con S/ 5 de faltante, una merma, una compra (y otra anulada) y la meta del mes.
	cajaCerrada(t, client, centro.ID, admin.ID, "100", "95")
	crear(t, client, &models.Merma{SucursalID: centro.ID, Descripcion: "Pollo", Unidad: "kg",
		Cantidad: numeric.MustParse("1"), Motivo: models.MermaVencido, Costo: numeric.MustParse("20")})
	for _, estado := range []string{models.CompraRegistrada, models.CompraAnulada} {
		crear(t, client, &models.Compra{SucursalID: centro.ID, TipoDoc: "factura", Fecha: hoy,
			Condicion: models.CompraContado, Total: numeric.MustParse("300"), Estado: estado})
	}
	crear(t, client, &models.MetaVenta{SucursalID: centro.ID, Mes: hoy.Format("2006-01"), Monto: numeric.MustParse("2000")})

	// Encuestas: 5 y 3 en el centro, 5 en el norte.
	crear(t, client, &models.Encuesta{SucursalID: centro.ID, PedidoID: seiscientos.ID, Puntaje: 5})
	crear(t, client, &models.Encuesta{SucursalID: centro.ID, PedidoID: cuatrocientos.ID, Puntaje: 3})

	// Checklists: uno llenado hoy al 70%, otro diario sin llenar.
	llenado := crear(t, client, &models.Checklist{Nombre: "Apertura", Tipo: "apertura", Frecuencia: models.FrecuenciaDiaria, Activo: true})
	sinLlenar := crear(t, client, &models.Checklist{Nombre: "Cierre", Tipo: "cierre", Frecuencia: models.FrecuenciaDiaria, Activo: true})
	asignar(t, client, catalogo.Checklists, centro.ID, llenado.ID, sinLlenar.ID)
	crear(t, client, &models.ChecklistRegistro{ChecklistID: llenado.ID, SucursalID: centro.ID, Nombre: "Apertura",
		Tipo: "apertura", Fecha: hoy, Evaluados: 10, Cumplidos: 7, Puntaje: numeric.MustParse("70")})

	// Turnos de ayer: uno no vino y otro llegó una hora tarde.
	turno := crear(t, client, &models.Turno{SucursalID: centro.ID, Nombre: "Mañana", Inicio: "08:00", Fin: "16:00", Tolerancia: 10, Activo: true})
	falto := crearEmpleado(t, client, centro.ID, "Ana", "mozo", true)
	tarde := crearEmpleado(t, client, centro.ID, "Beto", "mozo", true)
	for _, e := range []models.Empleado{falto, tarde} {
		crear(t, client, &models.TurnoAsignacion{SucursalID: centro.ID, EmpleadoID: e.ID, Fecha: ayer, TurnoID: &turno.ID})
	}
	crear(t, client, &models.Asistencia{EmpleadoID: tarde.ID, SucursalID: centro.ID, Fecha: ayer, Entrada: "09:00"})

	// Norte: una venta grande, un traslado que le llega y una orden de compra por recibir.
	cajaNorte := *crear(t, client, &models.Caja{SucursalID: norte.ID, UserID: admin.ID, Estado: models.CajaAbierta})
	grande := pedidoCobrado(t, client, cajaNorte, admin.ID, "2000", alMediodia(hoy))
	crear(t, client, &models.Encuesta{SucursalID: norte.ID, PedidoID: grande.ID, Puntaje: 5})
	crear(t, client, &models.Traslado{OrigenID: centro.ID, DestinoID: norte.ID, Estado: models.TrasladoEnviado})
	proveedor := proveedorDeOrden(t, client, "Avícola SAC")
	orden := crear(t, client, &models.OrdenCompra{ProveedorID: proveedor.ID, Estado: models.OrdenEnviada, Fecha: hoy, Condicion: models.CompraContado})
	item := crear(t, client, &models.OrdenCompraItem{OrdenCompraID: orden.ID, InsumoID: insumo.ID, Descripcion: "Pollo",
		Unidad: "kg", Cantidad: numeric.MustParse("5"), Costo: numeric.MustParse("4"), Subtotal: numeric.MustParse("20")})
	crear(t, client, &models.OrdenCompraDestino{OrdenCompraID: orden.ID, OrdenCompraItemID: item.ID, SucursalID: norte.ID,
		Cantidad: numeric.MustParse("5")})

	res := client.ActingAs(&admin).GetJSON("/api/cadena?periodo=rango&desde="+ayer.String()+"&hasta="+hoy.String()).AssertOK().
		AssertJSONPath("data.filtros.periodo", "rango").
		AssertJSONPath("data.mes", hoy.Format("2006-01")).
		AssertJSONCount("data.sucursales", 2).
		AssertJSONPath("data.anterior", nil)

	// El norte vende más: va primero.
	res.AssertJSONPath("data.sucursales.0.sucursal_id", norte.ID).
		AssertJSONPath("data.sucursales.0.puesto", 1).
		AssertJSONPath("data.sucursales.0.vendido", "2000.00").
		AssertJSONPath("data.sucursales.0.traslados_por_recibir", 1).
		AssertJSONPath("data.sucursales.0.ordenes_por_recibir", 1).
		AssertJSONPath("data.sucursales.0.meta", nil).
		AssertJSONPath("data.sucursales.0.alertas", []any{})

	res.AssertJSONPath("data.sucursales.1.sucursal_id", centro.ID).
		AssertJSONPath("data.sucursales.1.puesto", 2).
		AssertJSONPath("data.sucursales.1.vendido", "1090.00").
		AssertJSONPath("data.sucursales.1.pedidos", 3).
		AssertJSONPath("data.sucursales.1.promedio", "363.33").
		AssertJSONPath("data.sucursales.1.comensales", 4).
		AssertJSONPath("data.sucursales.1.por_persona", "250.00").
		AssertJSONPath("data.sucursales.1.descuentos", "10.00").
		AssertJSONPath("data.sucursales.1.promociones", "10.00").
		AssertJSONPath("data.sucursales.1.canales", map[string]any{"llevar": "100.00", "qr": "30.00"}).
		AssertJSONPath("data.sucursales.1.food_cost", "40.00").
		AssertJSONPath("data.sucursales.1.food_cost_objetivo", "30.00").
		AssertJSONPath("data.sucursales.1.mermas", "20.00").
		AssertJSONPath("data.sucursales.1.turnos_caja", 2).
		AssertJSONPath("data.sucursales.1.faltantes", "5.00").
		AssertJSONPath("data.sucursales.1.compras", "300.00").
		AssertJSONPath("data.sucursales.1.encuestas", 2).
		AssertJSONPath("data.sucursales.1.puntaje", "4.00").
		AssertJSONPath("data.sucursales.1.satisfechos", "50.00").
		AssertJSONPath("data.sucursales.1.meta", "2000.00").
		AssertJSONPath("data.sucursales.1.meta_cumplimiento", "54.50").
		AssertJSONPath("data.sucursales.1.checklists", 1).
		AssertJSONPath("data.sucursales.1.checklist_puntaje", "70.00").
		AssertJSONPath("data.sucursales.1.checklists_pendientes", 1).
		AssertJSONPath("data.sucursales.1.traslados_enviados", 1).
		AssertJSONPath("data.sucursales.1.turnos", 2).
		AssertJSONPath("data.sucursales.1.faltas", 1).
		AssertJSONPath("data.sucursales.1.tardanzas", 1).
		AssertJSONPathWhere("data.sucursales.1.alertas", func(alertas []string) bool {
			return slices.Contains(alertas, cadena.AlertaFoodCost) && slices.Contains(alertas, cadena.AlertaFaltante) &&
				slices.Contains(alertas, cadena.AlertaChecklist) && !slices.Contains(alertas, cadena.AlertaEncuesta)
		})

	// La cadena suma y pondera: ticket por cuentas, puntaje por respuestas, meta solo de quien la tiene.
	res.AssertJSONPath("data.cadena.sucursal", "Cadena").
		AssertJSONPath("data.cadena.vendido", "3090.00").
		AssertJSONPath("data.cadena.pedidos", 4).
		AssertJSONPath("data.cadena.promedio", "772.50").
		AssertJSONPath("data.cadena.por_persona", "500.00").
		AssertJSONPath("data.cadena.canales", map[string]any{"llevar": "100.00", "qr": "30.00"}).
		AssertJSONPath("data.cadena.encuestas", 3).
		AssertJSONPath("data.cadena.puntaje", "4.33").
		AssertJSONPath("data.cadena.satisfechos", "66.67").
		AssertJSONPath("data.cadena.faltantes", "5.00").
		AssertJSONPath("data.cadena.meta", "2000.00").
		AssertJSONPath("data.cadena.meta_cumplimiento", "54.50").
		AssertJSONPath("data.cadena.vendido_mes", "3090.00").
		AssertJSONPath("data.cadena.food_cost", nil).
		AssertJSONPath("data.cadena.traslados_por_recibir", 1).
		AssertJSONPath("data.cadena.checklists_pendientes", 1)

	client.ActingAs(&admin).Get("/cadena").AssertOK().AssertInertia("Cadena/Index").
		AssertProp("panel.filtros.periodo", "mes").
		AssertProp("panel.sucursales.0.sucursal_id", norte.ID)
}

func TestPanelDeLaCadenaFiltraElPeriodoYCompara(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "cadena.list")
	sucursal := client.Create(factories.Sucursal)
	hoy := date.Of(metas.Hoy(client.Context()))
	caja := *crear(t, client, &models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta})
	pedidoCobrado(t, client, caja, admin.ID, "100", alMediodia(hoy))
	pedidoCobrado(t, client, caja, admin.ID, "50", alMediodia(hoy.AddDays(-1)))
	pedidoCobrado(t, client, caja, admin.ID, "70", alMediodia(hoy.AddDays(-40)))
	api := client.ActingAs(&admin)

	api.GetJSON("/api/cadena?periodo=hoy&comparar=true").AssertOK().
		AssertJSONPath("data.filtros.desde", hoy.String()).
		AssertJSONPath("data.filtros.hasta", hoy.String()).
		AssertJSONPath("data.anterior.desde", hoy.AddDays(-1).String()).
		AssertJSONPath("data.sucursales.0.vendido", "100.00").
		AssertJSONPath("data.sucursales.0.anterior.vendido", "50.00").
		AssertJSONPath("data.cadena.anterior.vendido", "50.00")
	api.GetJSON("/api/cadena?periodo=ayer").AssertOK().AssertJSONPath("data.sucursales.0.vendido", "50.00")
	api.GetJSON("/api/cadena?periodo=rango&desde="+hoy.AddDays(-45).String()+"&hasta="+hoy.String()).AssertOK().
		AssertJSONPath("data.sucursales.0.vendido", "220.00").
		AssertJSONPath("data.sucursales.0.pedidos", 3)

	inicioMes := date.Date{Year: hoy.Year, Month: hoy.Month, Day: 1}
	api.GetJSON("/api/cadena").AssertOK().
		AssertJSONPath("data.filtros.periodo", "mes").
		AssertJSONPath("data.filtros.desde", inicioMes.String())
	api.GetJSON("/api/cadena?periodo=mes_anterior").AssertOK().
		AssertJSONPath("data.filtros.desde", inicioMes.AddMonths(-1).String()).
		AssertJSONPath("data.filtros.hasta", inicioMes.AddDays(-1).String())

	api.GetJSON("/api/cadena?periodo=rango&hasta=2026-12-01").AssertInvalidMessage("desde", "Elige desde qué día.")
	api.GetJSON("/api/cadena?periodo=rango&desde=2026-12-10&hasta=2026-12-01").
		AssertInvalidMessage("hasta", "El fin no puede ser antes del inicio.")
	api.GetJSON("/api/cadena?periodo=rango&desde=2025-01-01&hasta=2026-12-01").
		AssertInvalidMessage("hasta", "Elige un periodo de hasta un año.")
}

func TestPeriodoAnteriorEquivalente(t *testing.T) {
	casos := []struct {
		periodo, desde, hasta, antesDesde, antesHasta string
	}{
		{cadena.PeriodoHoy, "2026-12-10", "2026-12-10", "2026-12-09", "2026-12-09"},
		{cadena.PeriodoSemana, "2026-12-07", "2026-12-09", "2026-11-30", "2026-12-02"},
		{cadena.PeriodoMes, "2026-03-01", "2026-03-31", "2026-02-01", "2026-02-28"},
		{cadena.PeriodoMesAnterior, "2026-11-01", "2026-11-30", "2026-10-01", "2026-10-31"},
		{cadena.PeriodoRango, "2026-12-01", "2026-12-10", "2026-11-21", "2026-11-30"},
	}
	for _, c := range casos {
		antes := cadena.Filtros{Periodo: c.periodo, Desde: c.desde, Hasta: c.hasta}.Anterior()
		if antes.Desde != c.antesDesde || antes.Hasta != c.antesHasta {
			t.Errorf("%s %s..%s: anterior %s..%s, se esperaba %s..%s",
				c.periodo, c.desde, c.hasta, antes.Desde, antes.Hasta, c.antesDesde, c.antesHasta)
		}
	}
}

func TestPanelDeLaCadenaConSucursalFijaSoloMuestraLaSuya(t *testing.T) {
	client := tests.New(t)
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	admin := userWithRole(t, client, models.RoleAdmin, "cadena.list")
	gerente := userWithRole(t, client, "Gerente", "cadena.list")
	asignarSucursal(t, client, &gerente, norte.ID)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list")
	hoy := alMediodia(date.Of(metas.Hoy(client.Context())))
	for sucursal, monto := range map[int64]string{centro.ID: "300", norte.ID: "200"} {
		caja := *crear(t, client, &models.Caja{SucursalID: sucursal, UserID: admin.ID, Estado: models.CajaAbierta})
		pedidoCobrado(t, client, caja, admin.ID, monto, hoy)
	}

	conGerente := client.ActingAs(&gerente)
	conGerente.GetJSON("/api/cadena?periodo=hoy").AssertOK().
		AssertJSONCount("data.sucursales", 1).
		AssertJSONPath("data.sucursales.0.sucursal_id", norte.ID).
		AssertJSONPath("data.cadena.vendido", "200.00")
	conGerente.Get("/cadena").AssertOK().AssertInertia("Cadena/Index").AssertProp("panel.cadena.pedidos", 1)

	client.ActingAs(&admin).GetJSON("/api/cadena?periodo=hoy").AssertOK().
		AssertJSONCount("data.sucursales", 2).
		AssertJSONPath("data.cadena.vendido", "500.00")
	client.ActingAs(&mozo).GetJSON("/api/cadena").AssertForbidden()
	client.ActingAs(&mozo).Get("/cadena").AssertForbidden()
}
