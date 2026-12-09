package bancos

import (
	"context"
	"fmt"

	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

// Parte es un trozo de un pago que se hace (una compra, un gasto, un sueldo): con qué método,
// cuánto y de dónde sale. Así se paga parte en efectivo de la caja y parte por transferencia.
type Parte struct {
	Metodo    string          `json:"metodo"`
	Monto     numeric.Decimal `json:"monto"`
	DesdeCaja bool            `json:"desde_caja"`
	CuentaID  *int64          `json:"cuenta_id"`
	Operacion *string         `json:"operacion"`
}

func (p *Parte) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Metodo, reglas.Requerido, reglas.Opcion(models.MetodosPago...)).Label("método de pago"),
		rule.Field(&p.Monto, reglas.MinNumero(0), reglas.MaxNumero(999999999)).Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&p.CuentaID).Label("cuenta").Invalid(reglas.NoEsNumero),
		rule.Field(&p.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
	)
}

// MaxPartes es en cuántas partes se puede dividir un pago.
const MaxPartes = 5

// NoCuadran: las partes de un pago no suman su total.
type NoCuadran struct {
	Suma, Total numeric.Decimal
}

func (e NoCuadran) Error() string {
	return fmt.Sprintf("los pagos suman %s y el total es %s", e.Suma, e.Total)
}

// Partes arma y revisa las partes de un pago. Sin pagos es una sola, la única que viene en los
// campos de siempre (sin monto: se lleva todo el total).
func Partes(ctx context.Context, pagos []Parte, unica Parte) ([]Parte, *web.Response) {
	if len(pagos) == 0 {
		unica.Operacion, unica.Monto = Limpia(unica.Operacion), numeric.Decimal{}
		if fail := revisarFuente(ctx, "", unica.Metodo, unica.DesdeCaja, unica.CuentaID, unica.Operacion); fail != nil {
			return nil, fail
		}
		return []Parte{unica}, nil
	}
	if len(pagos) > MaxPartes {
		return nil, web.Invalid("pagos", fmt.Sprintf("Divide el pago en máximo %d partes.", MaxPartes))
	}

	usadas := map[string]bool{}
	partes := make([]Parte, len(pagos))
	for i, p := range pagos {
		prefijo := fmt.Sprintf("pagos.%d.", i)
		if p.Monto.Sign() <= 0 {
			return nil, web.Invalid(prefijo+"monto", "El monto debe ser mayor que 0.")
		}
		p.Monto, p.Operacion = p.Monto.Round(2), Limpia(p.Operacion)
		if fail := revisarFuente(ctx, prefijo, p.Metodo, p.DesdeCaja, p.CuentaID, p.Operacion); fail != nil {
			return nil, fail
		}
		if p.CuentaID != nil && p.Operacion != nil {
			clave := fmt.Sprintf("%d:%s", *p.CuentaID, *p.Operacion)
			if usadas[clave] {
				return nil, web.Invalid(prefijo+"operacion", "Ese número de operación ya está en otra parte del pago.")
			}
			usadas[clave] = true
		}
		partes[i] = p
	}

	return partes, nil
}

// Completar pone el total en la parte única sin monto, o revisa que las partes sumen el total
// (o devuelve NoCuadran).
func Completar(partes []Parte, total numeric.Decimal) ([]Parte, error) {
	total = total.Round(2)
	if len(partes) == 1 && partes[0].Monto.Sign() == 0 {
		partes[0].Monto = total
		return partes, nil
	}
	var suma numeric.Decimal
	for _, p := range partes {
		suma = suma.Add(p.Monto)
	}
	if suma.Cmp(total) != 0 {
		return nil, NoCuadran{Suma: suma, Total: total}
	}

	return partes, nil
}

// MetodoDe es el método con que se pagó: el de las partes si es uno solo, o "mixto".
func MetodoDe(partes []Parte) string {
	for _, p := range partes[1:] {
		if p.Metodo != partes[0].Metodo {
			return models.PagoMixto
		}
	}

	return partes[0].Metodo
}
