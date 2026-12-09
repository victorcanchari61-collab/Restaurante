// Package envivo avisa a las pantallas abiertas que algo cambió, para que se refresquen solas
// (la cocina ve el plato nuevo sin recargar). El aviso solo dice qué módulo y de qué sucursal:
// cada pantalla vuelve a pedir sus datos con los permisos de quien la mira.
package envivo

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/broadcast"
	"go.laravel.com/web"
)

// Canal es donde se avisan los cambios; lo escucha cualquier usuario con sesión.
const Canal = "cambios"

// Evento es el nombre del aviso.
const Evento = "cambio"

// Cambio es lo que lleva el aviso.
type Cambio struct {
	Modulo     string `json:"modulo"`
	SucursalID *int64 `json:"sucursal_id"`
}

// Lo que no cambia datos que otros estén mirando.
var sinAviso = map[string]bool{
	"login": true, "logout": true, "sucursal-activa": true, "broadcasting": true, "tokens": true,
}

// Avisar es el middleware que, tras una petición que cambió algo (POST, PUT, PATCH o DELETE que
// salió bien), avisa al resto de pantallas; la que hizo el cambio no recibe el aviso.
type Avisar struct{}

func (Avisar) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if r.Method == http.MethodGet || r.Method == http.MethodHead || res.Cause() != nil || res.Status >= http.StatusBadRequest {
		return res
	}
	cambio, ok := CambioDe(r.Route().URI, r.PathValue("sucursal"))
	if !ok {
		return res
	}

	r.Background(func(ctx context.Context) error {
		if err := broadcast.SendNow(broadcast.ToOthers(ctx), broadcast.Private(Canal), Evento, cambio); err != nil {
			slog.WarnContext(ctx, "No se pudo avisar el cambio en vivo.", "modulo", cambio.Modulo, "error", err)
		}
		return nil
	})

	return res
}

// CambioDe arma el aviso a partir de la ruta: "/api/sucursales/{sucursal}/gastos" es el módulo
// gastos de esa sucursal, "/pedidos/{pedido}/items" el módulo pedidos.
func CambioDe(uri, sucursal string) (Cambio, bool) {
	uri = strings.TrimPrefix(uri, "/api")
	partes := strings.Split(strings.Trim(uri, "/"), "/")
	if len(partes) >= 3 && partes[0] == "sucursales" && partes[1] == "{sucursal}" {
		partes = partes[2:]
	}
	modulo := partes[0]
	if modulo == "" || sinAviso[modulo] {
		return Cambio{}, false
	}

	cambio := Cambio{Modulo: modulo}
	if id, err := strconv.ParseInt(sucursal, 10, 64); err == nil {
		cambio.SucursalID = &id
	}

	return cambio, true
}
