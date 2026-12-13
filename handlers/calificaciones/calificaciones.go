// Package calificaciones es la encuesta que el cliente abre desde el QR de su ticket para calificar
// su visita. No pide sesión: el token firmado del pedido es la llave, y cada pedido se califica una vez.
package calificaciones

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

// Cómo está la encuesta de un pedido para el cliente.
const (
	Abierta    = "abierta"
	Respondida = "respondida"
	PorCobrar  = "por_cobrar"
	Vencida    = "vencida"
)

type CalificacionForm struct {
	Puntaje    int     `json:"puntaje"`
	Comida     *int    `json:"comida"`
	Atencion   *int    `json:"atencion"`
	Rapidez    *int    `json:"rapidez"`
	Limpieza   *int    `json:"limpieza"`
	Comentario *string `json:"comentario"`
	Nombre     *string `json:"nombre"`
	Contacto   *string `json:"contacto"`
}

func (f *CalificacionForm) Rules() validation.Rules {
	estrellas := func(campo **int, nombre string) rule.FieldRules {
		return rule.Field(campo, reglas.MinNumero(1), reglas.MaxNumero(5)).Label(nombre).Invalid(reglas.NoEsNumero)
	}

	return validation.For(f,
		rule.Field(&f.Puntaje, rule.Required.Message("Elige de 1 a 5 estrellas."), reglas.MinNumero(1), reglas.MaxNumero(5)).
			Label("calificación").Invalid(reglas.NoEsNumero),
		estrellas(&f.Comida, "comida"),
		estrellas(&f.Atencion, "atención"),
		estrellas(&f.Rapidez, "rapidez"),
		estrellas(&f.Limpieza, "limpieza"),
		rule.Field(&f.Comentario, reglas.MaxTexto(1000)).Label("comentario"),
		rule.Field(&f.Nombre, reglas.MaxTexto(80)).Label("nombre"),
		rule.Field(&f.Contacto, reglas.MaxTexto(100)).Label("contacto"),
	)
}

// Enlace es la dirección pública de la encuesta del pedido, la que va en el QR del ticket.
func Enlace(ctx context.Context, pedidoID int64) (string, error) {
	return urls.Route(ctx, "encuesta.show", "token", models.TokenEncuesta(ctx, pedidoID))
}

// Codigo es el enlace de la encuesta con su QR listo para mostrar en pantalla.
type Codigo struct {
	URL string `json:"url"`
	QR  string `json:"qr"`
}

// CodigoDe arma el enlace y el QR de la encuesta del pedido; la caja lo muestra al cobrar.
func CodigoDe(ctx context.Context, pedidoID int64) (Codigo, error) {
	enlace, err := Enlace(ctx, pedidoID)
	if err != nil {
		return Codigo{}, err
	}
	png, err := qrcode.Encode(enlace, qrcode.Medium, 256)
	if err != nil {
		return Codigo{}, err
	}

	return Codigo{URL: enlace, QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}, nil
}

// Visita es el pedido del token con su encuesta, si ya la respondieron.
type Visita struct {
	Pedido   models.Pedido
	Encuesta *models.Encuesta
}

// Buscar encuentra el pedido del token; un token que no firmamos o de un pedido anulado responde 404.
func Buscar(ctx context.Context, token string) (Visita, *web.Response) {
	var visita Visita
	pedidoID, ok := models.PedidoDeEncuesta(ctx, token)
	if !ok {
		return visita, web.Abort(http.StatusNotFound)
	}

	pedidos, err := model.Query[models.Pedido]().WhereEq("id", pedidoID).WhereNe("estado", models.PedidoAnulado).
		With("user").Get(ctx)
	if err != nil {
		return visita, web.Fail(err)
	}
	if len(pedidos) == 0 {
		return visita, web.Abort(http.StatusNotFound)
	}
	visita.Pedido = pedidos[0]

	encuestas, err := model.Query[models.Encuesta]().WhereEq("pedido_id", pedidoID).Limit(1).Get(ctx)
	if err != nil {
		return visita, web.Fail(err)
	}
	if len(encuestas) > 0 {
		visita.Encuesta = &encuestas[0]
	}

	return visita, nil
}

// Estado dice si el cliente ya puede calificar: después del cobro, hasta DiasEncuesta días, una vez.
func (v Visita) Estado(ctx context.Context) string {
	switch {
	case v.Encuesta != nil:
		return Respondida
	case v.Pedido.Estado != models.PedidoPagado || v.Pedido.CobradoEn == nil:
		return PorCobrar
	case date.Now(ctx).Sub(*v.Pedido.CobradoEn) > models.DiasEncuesta*24*time.Hour:
		return Vencida
	}

	return Abierta
}

var motivos = map[string]string{
	Respondida: "Esta visita ya fue calificada. ¡Gracias!",
	PorCobrar:  "La encuesta se abre cuando se cobra la cuenta.",
	Vencida:    "Esta encuesta ya venció.",
}

// Calificar guarda la encuesta del pedido del token si todavía se puede responder.
func Calificar(r *web.Request) (models.Encuesta, *web.Response) {
	var encuesta models.Encuesta
	visita, fail := Buscar(r, r.PathValue("token"))
	if fail != nil {
		return encuesta, fail
	}
	if estado := visita.Estado(r); estado != Abierta {
		return encuesta, web.Invalid("puntaje", motivos[estado])
	}

	form, err := r.Validate[CalificacionForm]()
	if err != nil {
		return encuesta, web.Fail(err)
	}

	encuesta = models.Encuesta{
		SucursalID: visita.Pedido.SucursalID, PedidoID: visita.Pedido.ID, Puntaje: form.Puntaje,
		Comida: form.Comida, Atencion: form.Atencion, Rapidez: form.Rapidez, Limpieza: form.Limpieza,
		Comentario: limpio(form.Comentario), Nombre: limpio(form.Nombre), Contacto: limpio(form.Contacto),
	}
	err = model.Create(r, &encuesta)
	if db.IsUniqueViolation(err) {
		return encuesta, web.Invalid("puntaje", motivos[Respondida])
	}
	if err != nil {
		return encuesta, web.Fail(err)
	}

	return encuesta, nil
}

// limpio quita los espacios de un texto opcional; vacío es nil.
func limpio(texto *string) *string {
	if texto == nil || strings.TrimSpace(*texto) == "" {
		return nil
	}

	return new(strings.TrimSpace(*texto))
}

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	visita, fail := Buscar(r, token)
	if fail != nil {
		return fail
	}
	sucursal, err := model.Find[models.Sucursal](r, visita.Pedido.SucursalID)
	if err != nil {
		return web.Fail(err)
	}

	var mozo *string
	if visita.Pedido.User != nil {
		if nombres := strings.Fields(visita.Pedido.User.Name); len(nombres) > 0 {
			mozo = &nombres[0]
		}
	}

	return inertia.Render("Encuesta/Show", inertia.Props{
		"token":    token,
		"estado":   visita.Estado(r),
		"sucursal": map[string]any{"nombre": sucursal.Nombre},
		"mozo":     mozo,
		"puntaje":  puntaje(visita.Encuesta),
	})
}

func puntaje(e *models.Encuesta) *int {
	if e == nil {
		return nil
	}

	return &e.Puntaje
}

func Store(r *web.Request) *web.Response {
	if _, fail := Calificar(r); fail != nil {
		return fail
	}

	return web.RedirectRoute("encuesta.show", "token", r.PathValue("token"))
}
