package impresion

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

func TestImprimeCierreDeCaja(t *testing.T) {
	abrio, cerro := models.User{ID: 1, Name: "Ana Quispe"}, models.User{ID: 2, Name: "Beto Rojas"}
	esperado, contado, fondo := numeric.MustParse("120"), numeric.MustParse("118"), numeric.MustParse("50")
	apertura := time.Date(2026, 12, 8, 14, 0, 0, 0, time.UTC)
	cierre := apertura.Add(5*time.Hour + 20*time.Minute)
	nota := "Faltó sencillo"
	arqueo := db.NewJSON([]models.Conteo{
		{Denominacion: numeric.MustParse("100"), Cantidad: 1}, {Denominacion: numeric.MustParse("10"), Cantidad: 1},
		{Denominacion: numeric.MustParse("0.50"), Cantidad: 16},
	})
	c := CierreCaja{
		Caja: models.Caja{
			ID: 12, UserID: 1, Estado: models.CajaCerrada, MontoInicial: numeric.MustParse("100"),
			DesdeBoveda: numeric.MustParse("20"), MontoEsperado: &esperado, MontoContado: &contado,
			FondoSiguiente: &fondo, Arqueo: &arqueo, Nota: &nota, CreatedAt: apertura, CerradaEn: &cierre,
			User: &abrio, Cerrador: &cerro, Sucursal: &models.Sucursal{Nombre: "Sede Miraflores", Direccion: "AV. LARCO 123"},
		},
		PorMetodo: map[string]numeric.Decimal{
			models.PagoEfectivo: numeric.MustParse("30"), models.PagoYape: numeric.MustParse("20"),
		},
		Ventas: numeric.MustParse("50"), Cuentas: 2, Egresos: numeric.MustParse("10"),
		Movimientos: []models.CajaMovimiento{{Tipo: models.MovimientoEgreso, Monto: numeric.MustParse("10"),
			Concepto: "Compra de hielo para la barra", CreatedAt: apertura.Add(time.Hour)}},
		ImpresoEn: cierre,
	}

	salida := os.Getenv("IMPRESION_SALIDA")
	for _, formato := range []string{Ticket, A4} {
		pdf, err := PDFCierre(c, formato)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(pdf, []byte("%PDF")) {
			t.Fatalf("cierre %s no es un PDF", formato)
		}
		if salida != "" {
			os.WriteFile(filepath.Join(salida, "cierre-"+formato+".pdf"), pdf, 0o644)
		}
	}
	if got := diferencia(*c.Caja.Diferencia()); got != "Faltante 2.00" {
		t.Fatalf("diferencia = %q", got)
	}
}
