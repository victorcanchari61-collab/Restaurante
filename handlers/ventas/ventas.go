// Package ventas es el historial de ventas de una sucursal: los pedidos ya cobrados o anulados.
package ventas

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

const dia = "2006-01-02"

type Filtros struct {
	Desde  string `json:"desde"`
	Hasta  string `json:"hasta"`
	Tipo   string `json:"tipo"`
	Estado string `json:"estado"`
}

func (f *Filtros) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Desde, rule.DateFormat(dia)),
		rule.Field(&f.Hasta, rule.DateFormat(dia)),
		rule.Field(&f.Tipo, reglas.Opcion(models.PedidoEnMesa, models.PedidoParaLlevar, models.PedidoDelivery)),
		rule.Field(&f.Estado, reglas.Opcion(models.PedidoPagado, models.PedidoAnulado)),
	)
}

// Resumen son las cifras de lo cobrado en el periodo; lo anulado no suma.
type Resumen struct {
	Vendido   numeric.Decimal            `json:"vendido"`
	Pedidos   int                        `json:"pedidos"`
	Anulados  int                        `json:"anulados"`
	Promedio  numeric.Decimal            `json:"promedio"`
	Propinas  numeric.Decimal            `json:"propinas"`
	PorMetodo map[string]numeric.Decimal `json:"por_metodo"`
}

// Buscar lee los filtros (por defecto, hoy en hora de Perú) y trae los pedidos cerrados de la sucursal.
func Buscar(r *web.Request, sucursalID int64) (Filtros, []models.Pedido, Resumen, *web.Response) {
	hoy := models.Ahora().Format(dia)
	filtros := Filtros{Desde: hoy, Hasta: hoy}
	if err := r.QueryInto(&filtros); err != nil {
		return filtros, nil, Resumen{}, web.Fail(err)
	}
	if filtros.Desde == "" {
		filtros.Desde = hoy
	}
	if filtros.Hasta == "" || filtros.Hasta < filtros.Desde {
		filtros.Hasta = filtros.Desde
	}
	desde, _ := time.ParseInLocation(dia, filtros.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, filtros.Hasta, models.Lima)

	consulta := model.Query[models.Pedido]().
		WhereEq("sucursal_id", sucursalID).
		WhereGe("created_at", desde).
		WhereLt("created_at", hasta.AddDate(0, 0, 1)).
		With("mesa", "user", "pagos", "comprobantes").
		WithCount("items").
		OrderByDesc("id").
		Limit(1000)
	if filtros.Estado != "" {
		consulta = consulta.WhereEq("estado", filtros.Estado)
	} else {
		consulta = consulta.WhereIn("estado", []string{models.PedidoPagado, models.PedidoAnulado})
	}
	if filtros.Tipo != "" {
		consulta = consulta.WhereEq("tipo", filtros.Tipo)
	}

	pedidos, err := consulta.Get(r)
	if err != nil {
		return filtros, nil, Resumen{}, web.Fail(err)
	}

	return filtros, pedidos, Resumir(pedidos), nil
}

func Resumir(pedidos []models.Pedido) Resumen {
	resumen := Resumen{PorMetodo: map[string]numeric.Decimal{}}
	for _, p := range pedidos {
		if p.Estado == models.PedidoAnulado {
			resumen.Anulados++
			continue
		}
		resumen.Pedidos++
		resumen.Vendido = resumen.Vendido.Add(p.PorPagar())
		resumen.Propinas = resumen.Propinas.Add(p.Propina)
		for _, pago := range p.Pagos {
			resumen.PorMetodo[pago.Metodo] = resumen.PorMetodo[pago.Metodo].Add(pago.Monto)
		}
	}
	if resumen.Pedidos > 0 {
		resumen.Promedio = resumen.Vendido.Div(numeric.FromInt(int64(resumen.Pedidos)), 2)
	}

	return resumen
}

// Index lleva al historial de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("venta.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "ventas.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("venta.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	filtros, pedidos, resumen, fail := Buscar(r, sucursal.ID)
	if fail != nil {
		return fail
	}

	var sucursales []models.Sucursal
	if err := task.Run(r, func(ctx context.Context) (err error) {
		sucursales, err = sucursalactiva.Disponibles(r)
		return err
	}); err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Ventas/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"filtros":    filtros,
		"pedidos":    pedidos,
		"resumen":    resumen,
	})
}
