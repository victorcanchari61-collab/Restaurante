package impresion

import (
	"bytes"
	"encoding/base64"
	"image"
	colores "image/color"
	"image/draw"
	pngenc "image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/numeric"

	"app/models"
	"app/sunat"
)

func ejemplo() Documento {
	hash, mensaje, comercial := "dGVzdGhhc2gxMjM0NTY3ODkw", "La Boleta numero B001-1, ha sido aceptada", "Restaurante Demo"
	efectivo := numeric.MustParse("100")
	mesa := models.Mesa{Numero: "5"}
	linea := func(cant int64, nombre, total string) models.ComprobanteLinea {
		t := numeric.MustParse(total)
		valor := t.Mul(numeric.FromInt(100)).Div(numeric.FromInt(118), 2)
		return models.ComprobanteLinea{
			Descripcion: nombre, Unidad: "NIU", Cantidad: numeric.FromInt(cant), Afectacion: sunat.Gravado,
			PrecioUnitario: t.Div(numeric.FromInt(cant), 10), ValorVenta: valor, IGV: t.Sub(valor), Total: t,
		}
	}

	return Documento{
		Comprobante: models.Comprobante{
			Tipo: models.TipoBoleta, Serie: "B001", Numero: 1, Entorno: sunat.Beta, Estado: models.ComprobanteAceptado,
			EmitidoEn: time.Date(2026, 12, 8, 20, 12, 0, 0, time.UTC), Moneda: "PEN",
			ClienteTipoDoc: sunat.DocDNI, ClienteNumDoc: "45678912", ClienteNombre: "MARÍA PEÑA QUISPE",
			OpGravadas: numeric.MustParse("74.15"), IGV: numeric.MustParse("13.35"), Total: numeric.MustParse("87.50"),
			Hash: &hash, SunatMensaje: &mensaje,
			Lineas: []models.ComprobanteLinea{
				linea(2, "Lomo saltado con papas nativas y arroz", "50.00"),
				linea(1, "Ceviche clásico", "30.00"),
				linea(1, "Chicha morada (jarra)", "7.50"),
			},
		},
		Emisor: &models.Emisor{
			RUC: "20000000001", RazonSocial: "RESTAURANTE DEMO S.A.C.", NombreComercial: &comercial,
			Direccion: "AV. LARCO 123", Distrito: "MIRAFLORES", Provincia: "LIMA", TasaIGV: numeric.MustParse("18.00"),
		},
		Sucursal: models.Sucursal{Nombre: "Sede Miraflores", Direccion: "AV. LARCO 123"},
		Pedido: &models.Pedido{
			Mesa:    &mesa,
			Propina: numeric.MustParse("5"),
			Pagos: []models.Pago{
				{Metodo: models.PagoEfectivo, Monto: numeric.MustParse("50"), Recibido: &efectivo, Vuelto: numeric.MustParse("50")},
				{Metodo: models.PagoYape, Monto: numeric.MustParse("42.50")},
			},
		},
	}
}

func TestImprimeTicketYA4(t *testing.T) {
	boleta := ejemplo()
	nota := ejemplo()
	nota.Comprobante.Tipo, nota.Comprobante.Serie, nota.Comprobante.Estado = models.TipoNotaVenta, "NV01", models.ComprobanteEmitido
	nota.Comprobante.Hash, nota.Emisor = nil, nil

	credito := ejemplo()
	afectado := credito.Comprobante
	codigo, motivo := "07", "Devolución por ítem"
	credito.Comprobante.Tipo, credito.Comprobante.Serie, credito.Pedido = models.TipoNotaCredito, "BC01", nil
	credito.Comprobante.MotivoCodigo, credito.Comprobante.MotivoDescripcion = &codigo, &motivo
	credito.Afectado = &afectado

	// IMPRESION_SALIDA=carpeta deja los PDF para mirarlos.
	salida := os.Getenv("IMPRESION_SALIDA")
	for nombre, d := range map[string]Documento{"boleta": boleta, "nota": nota, "credito": credito} {
		for _, formato := range []string{Ticket, A4} {
			pdf, err := PDF(d, formato)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(pdf, []byte("%PDF")) {
				t.Fatalf("%s %s no es un PDF", nombre, formato)
			}
			if salida != "" {
				os.WriteFile(filepath.Join(salida, nombre+"-"+formato+".pdf"), pdf, 0o644)
			}
		}
	}

	if qr := boleta.qr(); qr == nil {
		t.Fatal("la boleta debe llevar QR")
	}
	if nota.qr() != nil {
		t.Fatal("la nota de venta no lleva QR")
	}
}

func TestElTicketLlevaElQRDeLaEncuesta(t *testing.T) {
	sin := ejemplo()
	con := ejemplo()
	con.Encuesta = "https://platyum.test/encuesta/1-abc"

	if con.qrEncuesta() == nil || sin.qrEncuesta() != nil {
		t.Fatal("solo el ticket con enlace lleva el QR de la encuesta")
	}
	if alto, base := ticket(con, 1000).GetY(), ticket(sin, 1000).GetY(); alto <= base+20 {
		t.Fatalf("el ticket con encuesta mide %.1f mm y sin ella %.1f mm", alto, base)
	}
	if _, err := PDF(con, Ticket); err != nil {
		t.Fatal(err)
	}
}

func TestElLogoSaleEnElTicketYElA4(t *testing.T) {
	var png bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 300, 120))
	draw.Draw(img, img.Bounds(), &image.Uniform{colores.RGBA{220, 38, 38, 255}}, image.Point{}, draw.Src)
	if err := pngenc.Encode(&png, img); err != nil {
		t.Fatal(err)
	}
	logo := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png.Bytes())

	con := ejemplo()
	con.Emisor.Logo = &logo
	if datos, tipo := con.logo(); datos == nil || tipo != "PNG" {
		t.Fatalf("logo = %d bytes, %q", len(datos), tipo)
	}
	if alto, base := ticket(con, 1000).GetY(), ticket(ejemplo(), 1000).GetY(); alto <= base {
		t.Fatalf("el ticket con logo mide %.1f mm y sin él %.1f mm", alto, base)
	}
	for _, formato := range []string{Ticket, A4} {
		pdf, err := PDF(con, formato)
		if err != nil {
			t.Fatal(err)
		}
		if salida := os.Getenv("IMPRESION_SALIDA"); salida != "" {
			os.WriteFile(filepath.Join(salida, "logo-"+formato+".pdf"), pdf, 0o644)
		}
	}

	if _, _, err := LeerLogo("data:image/gif;base64,R0lGOD"); err == nil {
		t.Fatal("un GIF no sirve de logo")
	}
	if _, _, err := LeerLogo("data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("no es png"))); err == nil {
		t.Fatal("un PNG roto no sirve de logo")
	}
}
