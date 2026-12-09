package ple

import (
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

var diciembre = Periodo{Anio: 2026, Mes: 12}

func dia(d int) date.Date {
	return date.Date{Year: 2026, Month: 12, Day: d}
}

func campos(t *testing.T, linea string, cuantos int) []string {
	t.Helper()
	if !strings.HasSuffix(linea, "|") {
		t.Fatalf("la línea debe terminar en |: %q", linea)
	}
	c := strings.Split(strings.TrimSuffix(linea, "|"), "|")
	if len(c) != cuantos {
		t.Fatalf("la línea tiene %d campos y debe tener %d: %q", len(c), cuantos, linea)
	}

	return c
}

func TestRegistroDeVentas(t *testing.T) {
	m := numeric.MustParse
	factura := Venta{
		CUO: "15", Emision: dia(3), Tipo: "01", Serie: "F001", Numero: 41, ClienteTipoDoc: "6", ClienteNumDoc: "20100066603",
		ClienteNombre: "CLIENTE | SAC", BaseGravada: m("1000"), IGV: m("180"), Total: m("1180"), Moneda: "PEN",
		Estado: VentaDelPeriodo,
	}
	nota := Venta{
		CUO: "16", Emision: dia(5), Tipo: "07", Serie: "FC01", Numero: 1, ClienteTipoDoc: "6", ClienteNumDoc: "20100066603",
		ClienteNombre: "CLIENTE SAC", BaseGravada: m("-100"), IGV: m("-18"), Total: m("-118"), Moneda: "PEN",
		Referencia: &Referencia{Emision: dia(3), Tipo: "01", Serie: "F001", Numero: "41"}, Estado: VentaDelPeriodo,
	}
	rechazada := Venta{
		CUO: "17", Emision: dia(6), Tipo: "03", Serie: "B001", Numero: 9, ClienteNombre: "CLIENTES VARIOS",
		BaseGravada: m("42.37"), IGV: m("7.63"), Total: m("50"), Moneda: "PEN", Estado: VentaAnulada,
	}
	libro := RegistroVentas(diciembre, []Venta{factura, nota, rechazada})

	lineas := strings.Split(strings.TrimSuffix(string(libro.TXT()), "\r\n"), "\r\n")
	if len(lineas) != 3 {
		t.Fatalf("%d líneas", len(lineas))
	}
	f := campos(t, lineas[0], 35)
	esperado := map[int]string{
		1: "20261200", 2: "15", 3: "M1", 4: "03/12/2026", 6: "01", 7: "F001", 8: "41", 10: "6", 11: "20100066603",
		12: "CLIENTE   SAC", 14: "1000.00", 16: "180.00", 18: "0.00", 25: "1180.00", 26: "PEN", 27: "1.000", 28: "", 35: "1",
	}
	for n, v := range esperado {
		if f[n-1] != v {
			t.Errorf("factura, campo %d: %q, se esperaba %q", n, f[n-1], v)
		}
	}

	nc := campos(t, lineas[1], 35)
	for n, v := range map[int]string{6: "07", 14: "-100.00", 16: "-18.00", 25: "-118.00", 28: "03/12/2026", 29: "01", 30: "F001", 31: "41"} {
		if nc[n-1] != v {
			t.Errorf("nota, campo %d: %q, se esperaba %q", n, nc[n-1], v)
		}
	}

	anulada := campos(t, lineas[2], 35)
	if anulada[13] != "0.00" || anulada[15] != "0.00" || anulada[24] != "0.00" || anulada[34] != "2" || anulada[9] != "" {
		t.Errorf("la boleta rechazada va en cero y con estado 2: %v", anulada)
	}

	if got := libro.Archivo("20000000001", diciembre); got != "LE2000000000120261200140100001111.txt" {
		t.Errorf("nombre: %s", got)
	}
	if got := RegistroVentas(diciembre, nil).Archivo("20000000001", diciembre); got != "LE2000000000120261200140100001011.txt" {
		t.Errorf("nombre sin datos: %s", got)
	}
}

func TestRegistroDeCompras(t *testing.T) {
	m := numeric.MustParse
	constancia := dia(10)
	conDetraccion := Compra{
		CUO: "8", Emision: dia(2), Tipo: "01", Serie: "F001", Numero: "77", ProveedorTipoDoc: "6",
		ProveedorNumDoc: "20123456789", ProveedorNombre: "Limpieza Total SAC", BaseGravada: m("1000"), IGV: m("180"),
		Total: m("1180"), Moneda: "PEN", DetraccionFecha: &constancia, DetraccionConstancia: "123456789",
		Estado: CompraConCredito,
	}
	conRetencion := Compra{
		CUO: "9", Emision: dia(4), Tipo: "01", Serie: "E001", Numero: "5", ProveedorTipoDoc: "6",
		ProveedorNumDoc: "20999999991", ProveedorNombre: "Carnes SAC", BaseGravada: m("847.46"), IGV: m("152.54"),
		Total: m("1000"), Moneda: "PEN", Retencion: true, Estado: CompraConCredito,
	}
	boleta := Compra{
		CUO: "10", Emision: dia(4), Tipo: "03", Serie: "B001", Numero: "3", ProveedorTipoDoc: "1",
		ProveedorNumDoc: "45678912", ProveedorNombre: "Bodega Ana", NoGravada: m("35.5"), Total: m("35.5"), Moneda: "PEN",
		Estado: CompraSinCredito,
	}
	libro := RegistroCompras(diciembre, []Compra{conDetraccion, conRetencion, boleta})
	lineas := strings.Split(strings.TrimSuffix(string(libro.TXT()), "\r\n"), "\r\n")

	d := campos(t, lineas[0], 42)
	for n, v := range map[int]string{
		1: "20261200", 3: "M1", 4: "02/12/2026", 6: "01", 7: "F001", 9: "77", 11: "6", 12: "20123456789",
		14: "1000.00", 15: "180.00", 20: "0.00", 24: "1180.00", 25: "PEN", 26: "1.000", 32: "10/12/2026", 33: "123456789",
		34: "", 42: "1",
	} {
		if d[n-1] != v {
			t.Errorf("con detracción, campo %d: %q, se esperaba %q", n, d[n-1], v)
		}
	}
	r := campos(t, lineas[1], 42)
	if r[33] != "1" || r[31] != "" || r[32] != "" {
		t.Errorf("con retención: %v", r)
	}
	b := campos(t, lineas[2], 42)
	if b[5] != "03" || b[13] != "0.00" || b[19] != "35.50" || b[41] != "0" {
		t.Errorf("boleta: %v", b)
	}
	if got := libro.Archivo("20000000001", diciembre); got != "LE2000000000120261200080100001111.txt" {
		t.Errorf("nombre: %s", got)
	}
}

func TestCSVParaExcel(t *testing.T) {
	csv := string(RegistroVentas(diciembre, []Venta{{CUO: "1", Emision: dia(1), Tipo: "03", Serie: "B001", Numero: 1,
		ClienteNombre: "PEREZ; JUAN", Total: numeric.FromInt(10), Moneda: "PEN", Estado: VentaDelPeriodo}}).CSV())
	if !strings.HasPrefix(csv, "\xEF\xBB\xBFPeriodo;CUO;Correlativo;Fecha de emisión;") {
		t.Fatalf("encabezado: %q", csv[:60])
	}
	filas := strings.Split(strings.TrimSuffix(csv, "\r\n"), "\r\n")
	if len(filas) != 2 || len(strings.Split(filas[0], ";")) != 35 || !strings.Contains(filas[1], `;"PEREZ; JUAN";`) {
		t.Fatalf("filas: %q", filas)
	}
}

func TestSerieNumero(t *testing.T) {
	for doc, esperado := range map[string][2]string{"f001-00077": {"F001", "77"}, "E001-5": {"E001", "5"}, "12345": {"", "12345"}} {
		serie, numero := SerieNumero(doc)
		if serie != esperado[0] || numero != esperado[1] {
			t.Errorf("%s: %s %s", doc, serie, numero)
		}
	}
}
