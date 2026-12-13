// Package combos guarda qué platos lleva un combo (o menú del día): por grupos, cada uno con un plato
// fijo o varios para elegir uno ("Entrada": causa o tequeños), y lo que suma al precio elegir cada uno.
package combos

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/productos"
	"app/models"
	"app/reglas"
)

type ComboForm struct {
	Grupos []GrupoForm `json:"grupos"`
}

func (f *ComboForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Grupos,
			rule.Required.Message("Agrega al menos un grupo de platos."),
			rule.Max(10).Message("Un combo lleva como máximo :max grupos."),
		).Label("grupos"),
	)
}

type GrupoForm struct {
	Nombre string      `json:"nombre"`
	Platos []PlatoForm `json:"platos"`
}

func (g *GrupoForm) Rules() validation.Rules {
	return validation.For(g,
		rule.Field(&g.Nombre, reglas.Requerido, reglas.MaxTexto(60)).Label("nombre"),
		rule.Field(&g.Platos,
			rule.Required.Message("Agrega al menos un plato al grupo."),
			rule.Max(20).Message("Un grupo lleva como máximo :max platos."),
		).Label("platos"),
	)
}

type PlatoForm struct {
	ProductoID int64           `json:"producto_id"`
	Extra      numeric.Decimal `json:"extra"`
}

func (p *PlatoForm) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.ProductoID, reglas.Requerido).Label("plato").Invalid(reglas.NoEsNumero),
		rule.Field(&p.Extra, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("extra").Invalid(reglas.NoEsNumero),
	)
}

// Guardar reemplaza los platos del combo por los enviados. Los que siguen en su grupo conservan su
// id, así lo ya pedido (y los pedidos QR por confirmar) los reconoce.
func Guardar(r *web.Request) (models.Producto, *web.Response) {
	if err := auth.Authorize(r, models.Can("producto.edit")); err != nil {
		return models.Producto{}, web.Fail(err)
	}

	combo, fail := productos.DelUsuario(r)
	if fail != nil {
		return combo, fail
	}
	if !combo.EsCombo() {
		return combo, web.Invalid("grupos", "Este producto no es un combo: cámbialo a tipo combo primero.")
	}

	form, err := r.Validate[ComboForm]()
	if err != nil {
		return combo, web.Fail(err)
	}
	if fail, err := revisar(r, combo, form); err != nil || fail != nil {
		if err != nil {
			return combo, web.Fail(err)
		}
		return combo, fail
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		existentes, err := model.Query[models.ComboComponente]().WhereEq("combo_id", combo.ID).Get(ctx)
		if err != nil {
			return err
		}
		previo := map[string]models.ComboComponente{}
		for _, c := range existentes {
			previo[clave(c.Grupo, c.ProductoID)] = c
		}

		quedan := map[int64]bool{}
		for orden, g := range form.Grupos {
			nombre := strings.TrimSpace(g.Nombre)
			for _, p := range g.Platos {
				c, ok := previo[clave(nombre, p.ProductoID)]
				if !ok {
					c = models.ComboComponente{ComboID: combo.ID, Grupo: nombre, ProductoID: p.ProductoID}
				}
				quedan[c.ID] = true
				c.Grupo, c.Orden, c.Extra = nombre, orden, p.Extra.Round(2)
				guardar := model.Save[models.ComboComponente]
				if c.ID == 0 {
					guardar = model.Create[models.ComboComponente]
				}
				if err := guardar(ctx, &c); err != nil {
					return err
				}
			}
		}

		for _, c := range existentes {
			if !quedan[c.ID] {
				if err := model.Delete(ctx, &c); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return combo, web.Fail(err)
	}

	combo, err = productos.Completo(r, combo.ID)
	if err != nil {
		return combo, web.Fail(err)
	}

	return combo, nil
}

// revisar valida que cada plato sea de la carta de la sucursal del combo, que no sea otro combo
// (ni el mismo) y que no se repitan grupos ni platos dentro de un grupo.
func revisar(ctx context.Context, combo models.Producto, form ComboForm) (*web.Response, error) {
	var ids []any
	for _, g := range form.Grupos {
		for _, p := range g.Platos {
			ids = append(ids, p.ProductoID)
		}
	}
	lista, err := model.Query[models.Producto]().WhereIn("id", ids).WhereEq("sucursal_id", combo.SucursalID).Get(ctx)
	if err != nil {
		return nil, err
	}
	carta := map[int64]models.Producto{}
	for _, p := range lista {
		carta[p.ID] = p
	}

	var invalidos validation.Errors
	grupos := map[string]bool{}
	for i, g := range form.Grupos {
		nombre := strings.ToLower(strings.TrimSpace(g.Nombre))
		if grupos[nombre] {
			invalidos.Add(fmt.Sprintf("grupos.%d.nombre", i), "Ya hay un grupo con ese nombre en el combo.")
		}
		grupos[nombre] = true

		platos := map[int64]bool{}
		for j, p := range g.Platos {
			campo := fmt.Sprintf("grupos.%d.platos.%d.producto_id", i, j)
			plato, ok := carta[p.ProductoID]
			switch {
			case !ok:
				invalidos.Add(campo, "Elige un plato de la carta de esta sucursal.")
			case plato.ID == combo.ID || plato.EsCombo():
				invalidos.Add(campo, "Un combo no puede llevar otro combo.")
			case platos[p.ProductoID]:
				invalidos.Add(campo, "Este plato ya está en el grupo.")
			}
			platos[p.ProductoID] = true
		}
	}
	if len(invalidos) > 0 {
		return web.InvalidErrors(invalidos), nil
	}

	return nil, nil
}

func clave(grupo string, productoID int64) string {
	return fmt.Sprintf("%s\x00%d", strings.ToLower(grupo), productoID)
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Combo guardado")

	return web.Back()
}
