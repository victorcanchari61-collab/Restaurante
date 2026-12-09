// Package bitacora deja constancia de quién cambió qué y cuándo: cada POST, PUT, PATCH o DELETE
// que salió bien deja una fila con el usuario, la sucursal, la ruta y los datos enviados sin sus
// secretos. Los intentos sin permiso (403) también quedan, porque son lo que más interesa auditar;
// lo que falló por datos inválidos o errores no cambió nada y no se anota.
package bitacora

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/envivo"
	"app/handlers/sucursalactiva"
	"app/models"
)

const (
	Crear    = "crear"
	Editar   = "editar"
	Eliminar = "eliminar"
	Anular   = "anular"

	// Oculto reemplaza el valor de un campo secreto.
	Oculto = "[oculto]"
)

// Lo que hace cada sub-recurso, por su último tramo: POST /cajas/{caja}/cierre es cerrar la caja.
var accionDeTramo = map[string]string{
	"anulacion": Anular, "cierre": "cerrar", "baja": "dar de baja", "traslado": "trasladar",
	"estado": "cambiar estado", "cobro": "cobrar", "cuenta": "pre-cuenta", "respuesta": "responder",
	"decision": "decidir", "atencion": "atender", "conteo": "contar", "envio": "enviar", "envios": "enviar",
	"pagos": "pagar", "abonos": "abonar", "movimientos": "movimiento", "posicion": "mover", "caja": "abrir",
	"juntas": "juntar", "permisos": "dar permiso", "puntos": "ajustar puntos",
}

// Acciones son todas las que puede tener una fila, para filtrar.
func Acciones() []string {
	acciones := []string{Crear, Editar, Eliminar}
	for _, a := range accionDeTramo {
		if !slices.Contains(acciones, a) {
			acciones = append(acciones, a)
		}
	}
	slices.Sort(acciones)

	return acciones
}

// Registrar es el middleware que anota en la bitácora cada cambio de quien inició sesión. Va en
// los grupos autenticados de rutas, después de la autenticación, para saber quién fue.
type Registrar struct{}

func (Registrar) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
		return next(r)
	}
	// La entrada se lee antes: el cuerpo de la petición ya no está cuando el handler termina.
	var entrada map[string]any
	if err := r.BindInto(&entrada); err != nil {
		entrada = nil
	}

	res := next(r)
	denegado := res.Status == http.StatusForbidden
	if !denegado && (res.Cause() != nil || res.Status >= http.StatusBadRequest) {
		return res
	}
	user := models.CurrentUser(r)
	route := r.Route()
	cambio, ok := envivo.CambioDe(route.URI, r.PathValue("sucursal"))
	if user == nil || !ok {
		return res
	}

	registro := models.Bitacora{
		UserID:     &user.ID,
		SucursalID: sucursalDe(r, user, cambio.SucursalID),
		Modulo:     cambio.Modulo,
		Accion:     AccionDe(r.Method, route.URI),
		Ruta:       talVez(route.Name),
		Metodo:     r.Method,
		URI:        recortar(route.URI, 255),
		Path:       recortar(r.URL.Path, 255),
		Canal:      canalDe(route.URI),
		IP:         talVez(r.IP()),
		Agente:     talVez(recortar(r.Header.Get("User-Agent"), 255)),
		Estado:     res.Status,
		CreatedAt:  time.Now(),
	}
	registro.Parametros.V = parametros(r, route.URI)
	registro.Entrada.V = Limpiar(entrada)

	r.Background(func(ctx context.Context) error {
		return model.Create(ctx, &registro)
	})

	return res
}

// AccionDe nombra lo que hizo la petición: DELETE es eliminar; un sub-recurso conocido dice su
// acción (POST …/anulacion es anular); lo demás, crear con POST y editar con PUT o PATCH.
func AccionDe(metodo, uri string) string {
	if metodo == http.MethodDelete {
		return Eliminar
	}
	tramos := strings.Split(strings.Trim(uri, "/"), "/")
	if accion, ok := accionDeTramo[tramos[len(tramos)-1]]; ok {
		return accion
	}
	if metodo == http.MethodPost {
		return Crear
	}

	return Editar
}

var parametro = regexp.MustCompile(`\{(\w+)\}`)

// parametros son los ids de la ruta: {"caja": "7"} en /cajas/{caja}/cierre.
func parametros(r *web.Request, uri string) map[string]string {
	valores := map[string]string{}
	for _, m := range parametro.FindAllStringSubmatch(uri, -1) {
		valores[m[1]] = r.PathValue(m[1])
	}
	if len(valores) == 0 {
		return nil
	}

	return valores
}

// sucursalDe es la de la ruta; si no la nombra, la fija del usuario o la que eligió en el menú.
func sucursalDe(r *web.Request, user *models.User, deLaRuta *int64) *int64 {
	if deLaRuta != nil {
		return deLaRuta
	}
	if user.SucursalID != nil {
		return user.SucursalID
	}
	if id := sucursalactiva.Recordada(r); id != 0 {
		return &id
	}

	return nil
}

func canalDe(uri string) string {
	if uri == "/api" || strings.HasPrefix(uri, "/api/") {
		return models.CanalAPI
	}

	return models.CanalWeb
}

const (
	maxTexto      = 300
	maxLista      = 50
	maxNiveles    = 6
	maxEntrada    = 16 << 10
	campoOmitido  = "_omitido"
	textoRecorte  = "…"
	textoArchivo  = "[archivo]"
	textoProfundo = "[…]"
)

var secretos = []string{"password", "contrasen", "token", "secret", "clave", "certificado", "api_key", "apikey", "private"}

// Secreto dice si un campo no debe guardarse: contraseñas, PIN, tokens, claves y certificados.
func Secreto(campo string) bool {
	c := strings.ToLower(campo)
	if c == "pin" || strings.HasPrefix(c, "pin_") || strings.HasSuffix(c, "_pin") {
		return true
	}

	return slices.ContainsFunc(secretos, func(s string) bool { return strings.Contains(c, s) })
}

// Limpiar deja la entrada lista para guardar: sin secretos ni archivos, con los textos y las
// listas largas recortados; si aun así es muy grande, solo se anota su tamaño.
func Limpiar(entrada map[string]any) map[string]any {
	if len(entrada) == 0 {
		return nil
	}
	limpia := limpiar(entrada, 0).(map[string]any)
	texto, err := json.Marshal(limpia)
	if err != nil || len(texto) > maxEntrada {
		return map[string]any{campoOmitido: fmt.Sprintf("Datos muy grandes (%d KB)", len(texto)>>10)}
	}

	return limpia
}

func limpiar(valor any, nivel int) any {
	switch v := valor.(type) {
	case map[string]any:
		if nivel >= maxNiveles {
			return textoProfundo
		}
		limpio := make(map[string]any, len(v))
		for campo, x := range v {
			if Secreto(campo) {
				limpio[campo] = Oculto
				continue
			}
			limpio[campo] = limpiar(x, nivel+1)
		}
		return limpio
	case []any:
		if nivel >= maxNiveles {
			return textoProfundo
		}
		limpio := make([]any, 0, min(len(v), maxLista+1))
		for _, x := range v[:min(len(v), maxLista)] {
			limpio = append(limpio, limpiar(x, nivel+1))
		}
		if len(v) > maxLista {
			limpio = append(limpio, fmt.Sprintf("… y %d más", len(v)-maxLista))
		}
		return limpio
	case string:
		return recortar(v, maxTexto)
	case *web.Upload:
		return textoArchivo
	}

	return valor
}

func recortar(texto string, n int) string {
	if utf8.RuneCountInString(texto) <= n {
		return texto
	}

	return string([]rune(texto)[:n-1]) + textoRecorte
}

func talVez(texto string) *string {
	if texto == "" {
		return nil
	}

	return &texto
}

// Borrar elimina lo anotado hace más de esos días.
func Borrar(ctx context.Context, dias int) (int64, error) {
	return model.Query[models.Bitacora]().WhereLt("created_at", time.Now().AddDate(0, 0, -dias)).Delete(ctx)
}
