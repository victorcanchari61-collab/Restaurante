// Package catalogo reparte entre las sucursales el catálogo común de la empresa: un solo registro por
// insumo, por proveedor (su RUC) y por cupón (su código), asignado a las sucursales que lo usan. Cada
// sucursal ve y usa solo lo que tiene asignado; lo ya registrado (compras, kardex, reportes) no cambia.
package catalogo

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Catalogo es la tabla que asigna los registros de un catálogo a las sucursales.
type Catalogo struct {
	pivote     string
	columna    string
	noAsignado string
}

var (
	Insumos     = Catalogo{"insumo_sucursal", "insumo_id", "Ese insumo no está asignado a esta sucursal."}
	Proveedores = Catalogo{"proveedor_sucursal", "proveedor_id", "Ese proveedor no está asignado a esta sucursal."}
	Cupones     = Catalogo{"cupon_sucursal", "cupon_id", "Ese cupón no vale en esta sucursal."}
	Checklists  = Catalogo{"checklist_sucursal", "checklist_id", "Ese checklist no está asignado a esta sucursal."}
)

// NoAsignado es el mensaje para un registro que la sucursal no tiene asignado.
func (c Catalogo) NoAsignado() string {
	return c.noAsignado
}

// De son los ids asignados a la sucursal, como subconsulta: WhereIn("id", catalogo.Insumos.De(id)).
func (c Catalogo) De(sucursalID int64) *db.Query {
	return db.Table(c.pivote).Select(c.columna).WhereEq("sucursal_id", sucursalID)
}

// Asignados dice cuáles de los ids tiene asignados la sucursal.
func (c Catalogo) Asignados(ctx context.Context, sucursalID int64, ids []int64) (map[int64]bool, error) {
	asignados := map[int64]bool{}
	if len(ids) == 0 {
		return asignados, nil
	}
	lista, err := db.Table(c.pivote).WhereEq("sucursal_id", sucursalID).WhereIn(c.columna, ids).Pluck[int64](ctx, c.columna)
	for _, id := range lista {
		asignados[id] = true
	}

	return asignados, err
}

// Revisar responde 422 en el campo si la sucursal no tiene asignado el id; sin id no hay nada que revisar.
func (c Catalogo) Revisar(ctx context.Context, sucursalID int64, id *int64, campo string) *web.Response {
	if id == nil {
		return nil
	}
	asignado, err := db.Table(c.pivote).WhereEq("sucursal_id", sucursalID).WhereEq(c.columna, *id).Exists(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if !asignado {
		return web.Invalid(campo, c.noAsignado)
	}

	return nil
}

// Sucursales son las sucursales a las que está asignado el registro.
func (c Catalogo) Sucursales(ctx context.Context, id int64) ([]int64, error) {
	return db.Table(c.pivote).WhereEq(c.columna, id).OrderBy("sucursal_id").Pluck[int64](ctx, "sucursal_id")
}

// Asignar agrega la sucursal a los registros que aún no la tienen.
func (c Catalogo) Asignar(ctx context.Context, sucursalID int64, ids ...int64) error {
	if len(ids) == 0 {
		return nil
	}
	filas := make([]db.Values, len(ids))
	for i, id := range ids {
		filas[i] = db.Values{c.columna: id, "sucursal_id": sucursalID}
	}
	_, err := db.Table(c.pivote).InsertOrIgnore(ctx, filas...)

	return err
}

// Guardar deja el registro asignado justo a esas sucursales.
func (c Catalogo) Guardar(ctx context.Context, id int64, sucursales []int64) error {
	quitar := db.Table(c.pivote).WhereEq(c.columna, id)
	if len(sucursales) > 0 {
		quitar = quitar.WhereNotIn("sucursal_id", sucursales)
	}
	if _, err := quitar.Delete(ctx); err != nil {
		return err
	}
	for _, s := range sucursales {
		if err := c.Asignar(ctx, s, id); err != nil {
			return err
		}
	}

	return nil
}

// Filtro es el filtro por sucursal de los listados del catálogo (?sucursal=).
type Filtro struct {
	Sucursal int64 `json:"sucursal"`
}

// Filtrar deja en la consulta los registros de la sucursal pedida y, para quien tiene una sucursal
// fija, solo los de la suya.
func Filtrar[T any](r *web.Request, c Catalogo, consulta *model.Builder[T]) (*model.Builder[T], Filtro) {
	var filtro Filtro
	_ = r.QueryInto(&filtro)
	if filtro.Sucursal > 0 {
		consulta = consulta.WhereIn("id", c.De(filtro.Sucursal))
	}
	if user := models.CurrentUser(r); user.SucursalID != nil {
		consulta = consulta.WhereIn("id", c.De(*user.SucursalID))
	}

	return consulta, filtro
}

// DelUsuario trae las sucursales del registro; para quien tiene una sucursal fija y no lo tiene
// asignado, responde 404 como con lo de otra sucursal.
func (c Catalogo) DelUsuario(r *web.Request, id int64) ([]int64, *web.Response) {
	sucursales, err := c.Sucursales(r, id)
	if err != nil {
		return nil, web.Fail(err)
	}
	if user := models.CurrentUser(r); user.SucursalID != nil && !slices.Contains(sucursales, *user.SucursalID) {
		return nil, web.Abort(http.StatusNotFound)
	}

	return sucursales, nil
}

// ReglaSucursales valida las sucursales elegidas en el formulario de un registro del catálogo.
func ReglaSucursales(sucursales *[]int64) rule.FieldRules {
	return rule.Field(sucursales,
		rule.Max(100).Message("Elige como máximo :max sucursales."),
		rule.Each(model.Exists[models.Sucursal]().Message("Esa sucursal no existe.")),
	).Label("sucursales")
}

// Elegir decide a qué sucursales queda asignado un registro que hoy tiene actuales (nil si es nuevo)
// cuando el usuario elige elegidas. Al editar, sin elegidas (nil) no cambia nada. Quien tiene una
// sucursal fija solo pone o quita la suya: las demás quedan como estaban aunque no vengan en la lista,
// pero no puede agregar otras. Siempre queda al menos una.
func Elegir(r *web.Request, elegidas, actuales []int64, nuevo bool) ([]int64, *web.Response) {
	if elegidas == nil && !nuevo {
		return actuales, nil
	}

	quedan := slices.Clone(elegidas)
	if user := models.CurrentUser(r); user.SucursalID != nil {
		propia := *user.SucursalID
		ajena := func(id int64) bool { return id != propia && !slices.Contains(actuales, id) }
		if slices.ContainsFunc(elegidas, ajena) {
			return nil, web.Invalid("sucursales", "Solo puedes asignar tu sucursal.")
		}
		quedan = slices.DeleteFunc(slices.Clone(actuales), func(id int64) bool { return id == propia })
		if slices.Contains(elegidas, propia) {
			quedan = append(quedan, propia)
		}
	}
	slices.Sort(quedan)
	quedan = slices.Compact(quedan)
	if len(quedan) == 0 {
		return nil, web.Invalid("sucursales", "Asigna al menos una sucursal.")
	}

	return quedan, nil
}

// PuedeBorrar: quien tiene una sucursal fija no borra lo que usan otras sucursales.
func PuedeBorrar(r *web.Request, sucursales []int64, campo string) *web.Response {
	user := models.CurrentUser(r)
	if user.SucursalID != nil && slices.ContainsFunc(sucursales, func(id int64) bool { return id != *user.SucursalID }) {
		return web.Invalid(campo, "Otras sucursales lo usan: quita solo tu sucursal al editarlo.")
	}

	return nil
}
