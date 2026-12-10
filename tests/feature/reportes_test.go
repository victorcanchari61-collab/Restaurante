package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestReporteSumaVentasComprasYGastosDelPeriodo(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "reporte.list", "gasto.create")
	sucursal := client.Create(factories.Sucursal)
	ctx := client.Context()
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	ahora := time.Now()
	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}
	if err := model.Create(ctx, &caja); err != nil {
		t.Fatal(err)
	}

	vender := func(total, descuento string, metodo string, cobrado time.Time, items int) {
		t.Helper()
		pedido := models.Pedido{
			SucursalID: sucursal.ID, UserID: admin.ID, Tipo: models.PedidoEnMesa, Estado: models.PedidoPagado, Personas: 2,
			Total: numeric.MustParse(total), Descuento: numeric.MustParse(descuento), CobradoEn: &cobrado,
		}
		if err := model.Create(ctx, &pedido); err != nil {
			t.Fatal(err)
		}
		item := models.PedidoItem{
			PedidoID: pedido.ID, ProductoID: lomo.ID, Nombre: "Lomo saltado", Precio: numeric.MustParse("25"),
			Cantidad: items, Ronda: 1, Estado: models.ItemEntregado,
		}
		pago := models.Pago{PedidoID: pedido.ID, CajaID: caja.ID, UserID: admin.ID, Metodo: metodo, Monto: pedido.PorPagar()}
		if err := model.Create(ctx, &item); err != nil {
			t.Fatal(err)
		}
		if err := model.Create(ctx, &pago); err != nil {
			t.Fatal(err)
		}
	}
	vender("50", "0", "efectivo", ahora, 2)
	vender("75", "5", "yape", ahora, 3)
	vender("999", "0", "efectivo", ahora.AddDate(0, -2, 0), 40) // fuera del periodo

	compra := models.CompraDe(sucursal.ID, nil, "ninguno", nil, date.Of(models.Ahora()), models.CompraContado, nil)
	compra.Total, compra.Estado = numeric.MustParse("40"), models.CompraRegistrada
	if err := model.Create(ctx, &compra); err != nil {
		t.Fatal(err)
	}
	api := client.ActingAs(&admin)
	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/gastos", map[string]any{
		"categoria": "servicios", "concepto": "Luz", "monto": "30", "metodo": "transferencia",
	}).AssertCreated()

	hoy := models.Ahora().Format("2006-01-02")
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/reportes"
	api.GetJSON(ruta+"?desde="+hoy+"&hasta="+hoy).AssertOK().
		AssertJSONPath("data.vendido", "120.00").
		AssertJSONPath("data.pedidos", 2).
		AssertJSONPath("data.promedio", "60.00").
		AssertJSONPath("data.comprado", "40.00").
		AssertJSONPath("data.gastado", "30.00").
		AssertJSONPath("data.resultado", "50.00").
		AssertJSONPath("data.productos.0.nombre", "Lomo saltado").
		AssertJSONPath("data.productos.0.cantidad", 5).
		AssertJSONPath("data.metodos.0.nombre", "yape").
		AssertJSONCount("data.por_dia", 1)
	api.GetJSON(ruta + "?desde=2026-02-01&hasta=2026-01-01").AssertInvalid("hasta")
	api.GetJSON(ruta + "?desde=2024-01-01&hasta=2026-01-01").AssertInvalid("hasta")
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/reportes").AssertOK().AssertInertia("Reportes/Index")
}
