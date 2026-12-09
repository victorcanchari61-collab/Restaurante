// Package itemestados mueve platos de un pedido por la cocina: preparando, listo, entregado (o de vuelta).
package itemestados

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type EstadoForm struct {
	Items  []int64 `json:"items"`
	Estado string  `json:"estado"`
}

func (f *EstadoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Required.Message("Elige al menos un plato."), rule.Max(100)).Label("platos"),
		rule.Field(&f.Estado, reglas.Requerido,
			reglas.Opcion(models.ItemEnviado, models.ItemPreparando, models.ItemListo, models.ItemEntregado),
		).Label("estado"),
	)
}

// Desde qué estados se llega a cada uno. Volver a "enviado" o a "preparando" deshace un toque de más.
var desde = map[string][]string{
	models.ItemEnviado:    {models.ItemPreparando, models.ItemListo},
	models.ItemPreparando: {models.ItemEnviado, models.ItemListo},
	models.ItemListo:      {models.ItemEnviado, models.ItemPreparando},
	models.ItemEntregado:  models.EnCocina,
}

// Cambiar pasa los platos al estado pedido. Los que ya cambiaron en otra pantalla (otro cocinero,
// el mozo) se saltan; si no queda ninguno, avisa.
func Cambiar(r *web.Request) ([]models.PedidoItem, *web.Response) {
	form, err := r.Validate[EstadoForm]()
	if err != nil {
		return nil, web.Fail(err)
	}

	// La cocina mueve los platos; el mozo, que los lleva, los entrega.
	permiso := "cocina.preparar"
	if form.Estado == models.ItemEntregado {
		permiso = "pedido.create"
	}
	if err := auth.Authorize(r, models.Can(permiso)); err != nil {
		return nil, web.Fail(err)
	}

	items, err := model.Query[models.PedidoItem]().
		WhereIn("id", form.Items).WhereIn("estado", desde[form.Estado]).With("pedido").Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	usuario := models.CurrentUser(r)
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		if usuario.EnSucursal(item.Pedido.SucursalID) && item.Pedido.Estado != models.PedidoAnulado {
			ids = append(ids, item.ID)
		}
	}
	if len(ids) == 0 {
		return nil, web.Invalid("items", "Esos platos ya cambiaron; la pantalla se actualizó.")
	}

	ahora := time.Now()
	valores := db.Values{"estado": form.Estado, "updated_at": ahora}
	switch form.Estado {
	case models.ItemEnviado:
		valores["preparando_en"], valores["listo_en"] = nil, nil
	case models.ItemPreparando:
		valores["preparando_en"], valores["listo_en"] = ahora, nil
	case models.ItemListo:
		valores["listo_en"] = ahora
	case models.ItemEntregado:
		valores["entregado_en"] = ahora
	}
	if _, err := db.Table("pedido_items").WhereIn("id", ids).Update(r, valores); err != nil {
		return nil, web.Fail(err)
	}

	cambiados, err := model.Query[models.PedidoItem]().WhereIn("id", ids).OrderBy("id").Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	return cambiados, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Cambiar(r); fail != nil {
		return fail
	}

	return web.Back()
}
