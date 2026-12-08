package sunat_test

import (
	"os"
	"testing"
	"time"

	"go.laravel.com/numeric"

	"app/sunat"
	"app/tests"
)

// Prueba de verdad contra el entorno beta de SUNAT, con su RUC y usuario de pruebas.
// Sale a la red: solo corre con SUNAT_BETA=1.
func TestEnvioBeta(t *testing.T) {
	if os.Getenv("SUNAT_BETA") != "1" {
		t.Skip("define SUNAT_BETA=1 para enviar a e-beta.sunat.gob.pe")
	}
	ctx := tests.New(t).Context()
	cert, err := sunat.CertificadoDePrueba("20000000001", "EMPRESA DE PRUEBAS SAC")
	if err != nil {
		t.Fatal(err)
	}

	l := sunat.Linea{
		Codigo: "P1", Descripcion: "Lomo saltado", Unidad: "NIU", Cantidad: numeric.FromInt(2), Afectacion: sunat.Gravado,
		PrecioUnitario: numeric.MustParse("38.50"), ValorUnitario: numeric.MustParse("32.6271186441"),
		ValorVenta: numeric.MustParse("65.25"), IGV: numeric.MustParse("11.75"), Total: numeric.MustParse("77.00"),
	}
	boleta := sunat.Comprobante{
		Tipo: sunat.Boleta, Serie: "B001", Numero: int(time.Now().Unix() % 99999999), Emision: time.Now(), Moneda: "PEN",
		TasaIGV: numeric.FromInt(18),
		Empresa: sunat.Empresa{RUC: "20000000001", RazonSocial: "EMPRESA DE PRUEBAS SAC", NombreComercial: "RESTAURANTE",
			Direccion: "AV. LARCO 123", Ubigeo: "150122", Departamento: "LIMA", Provincia: "LIMA", Distrito: "MIRAFLORES"},
		Cliente:    sunat.Cliente{TipoDoc: sunat.DocDNI, NumDoc: "00000000", Nombre: "CLIENTES VARIOS"},
		Lineas:     []sunat.Linea{l},
		OpGravadas: l.ValorVenta, IGV: l.IGV, Total: l.Total,
	}
	factura := boleta
	factura.Tipo, factura.Serie = sunat.Factura, "F001"
	factura.Cliente = sunat.Cliente{TipoDoc: sunat.DocRUC, NumDoc: "20100066603", Nombre: "CLIENTE DE PRUEBA SAC", Direccion: "AV. LIMA 456"}

	// Las notas corrigen la factura: la de crédito la anula y la de débito cobra un recargo.
	credito := factura
	credito.Tipo, credito.Serie = sunat.NotaCredito, "FC01"
	credito.Referencia = &sunat.Referencia{Tipo: sunat.Factura, Documento: factura.Documento(), Motivo: "01",
		Descripcion: "Anulación de la operación"}
	debito := factura
	debito.Tipo, debito.Serie = sunat.NotaDebito, "FD01"
	debito.Referencia = &sunat.Referencia{Tipo: sunat.Factura, Documento: factura.Documento(), Motivo: "03",
		Descripcion: "Recargo por consumo"}

	for _, c := range []sunat.Comprobante{factura, boleta, credito, debito} {
		firmado, _, err := sunat.Firmar(c.XML(), cert)
		if err != nil {
			t.Fatal(err)
		}
		r := sunat.Enviar(ctx, sunat.Beta, sunat.Credenciales{RUC: "20000000001", Usuario: "MODDATOS", Clave: "moddatos"}, c.Nombre(), firmado)
		t.Logf("%s: %s %s %s %v", c.Nombre(), r.Estado, r.Codigo, r.Mensaje, r.Notas)
		if r.Estado != sunat.Aceptado && r.Estado != sunat.Observado {
			t.Errorf("%s no fue aceptado", c.Nombre())
		}
	}
}
