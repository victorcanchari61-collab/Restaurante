package envivo

import (
	"net/url"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Conexion es lo que la app necesita para escuchar los avisos: la clave pública de Reverb y su
// puerto y esquema. El host es el mismo de la API (el de .env suele ser la dirección interna).
type Conexion struct {
	Activo  bool   `json:"activo"`
	Clave   string `json:"clave,omitempty"`
	Esquema string `json:"esquema,omitempty"`
	Puerto  int    `json:"puerto,omitempty"`
	Canal   string `json:"canal"`
	Evento  string `json:"evento"`
}

// ConexionDe arma la [Conexion] desde la configuración; si los avisos no salen por Reverb, la app
// sigue consultando cada cierto tiempo.
func ConexionDe(cfg config.Broadcasting) Conexion {
	c := Conexion{Canal: "private-" + Canal, Evento: Evento}
	reverb, ok := cfg.Connections[cfg.Connection]
	if !ok || reverb.Driver != "reverb" || reverb.Key == "" {
		return c
	}
	u, err := url.Parse(reverb.URL)
	if err != nil {
		return c
	}
	puerto, _ := strconv.Atoi(u.Port())
	if puerto == 0 {
		puerto = map[string]int{"https": 443}[u.Scheme]
		if puerto == 0 {
			puerto = 80
		}
	}

	return Conexion{Activo: true, Clave: reverb.Key, Esquema: u.Scheme, Puerto: puerto, Canal: c.Canal, Evento: c.Evento}
}

// Mostrar responde la [Conexion] para la app.
func Mostrar(cfg *config.Config) web.Handler {
	conexion := ConexionDe(cfg.Broadcasting)

	return func(*web.Request) *web.Response {
		return web.JSON(map[string]any{"data": conexion})
	}
}
