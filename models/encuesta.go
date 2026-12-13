package models

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
)

const (
	// PuntajeBajo es la calificación (o menos) que marca una visita para revisar.
	PuntajeBajo = 2
	// DiasEncuesta son los días después del cobro en que el cliente todavía puede calificar.
	DiasEncuesta = 30
	// EncuestasPorMinuto limita los envíos desde una misma IP.
	EncuestasPorMinuto = 10
)

// Encuesta es la calificación que el cliente deja de su visita desde el QR de su ticket: una por
// pedido. El mozo es quien abrió el pedido y el cajero quien lo cobró.
type Encuesta struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	PedidoID   int64     `json:"pedido_id"`
	Puntaje    int       `json:"puntaje"`
	Comida     *int      `json:"comida"`
	Atencion   *int      `json:"atencion"`
	Rapidez    *int      `json:"rapidez"`
	Limpieza   *int      `json:"limpieza"`
	Comentario *string   `json:"comentario"`
	Nombre     *string   `json:"nombre"`
	Contacto   *string   `json:"contacto"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Pedido *Pedido `json:"pedido,omitzero" model:"belongs_to"`
}

func (Encuesta) TableName() string {
	return "encuestas"
}

// Baja dice si la visita salió mal calificada.
func (e Encuesta) Baja() bool {
	return e.Puntaje <= PuntajeBajo
}

// TokenEncuesta es la llave de la encuesta de un pedido: su id firmado con la APP_KEY, así nadie
// puede calificar un pedido ajeno cambiando el número y no hace falta guardar nada en el pedido.
func TokenEncuesta(ctx context.Context, pedidoID int64) string {
	id := strconv.FormatInt(pedidoID, 36)

	return id + "-" + firmaEncuesta(ctx, id)
}

// PedidoDeEncuesta lee el pedido de un token; false si el token no es uno que firmamos.
func PedidoDeEncuesta(ctx context.Context, token string) (int64, bool) {
	id, firma, ok := strings.Cut(token, "-")
	if !ok || !hmac.Equal([]byte(firma), []byte(firmaEncuesta(ctx, id))) {
		return 0, false
	}
	pedidoID, err := strconv.ParseInt(id, 36, 64)
	if err != nil || pedidoID <= 0 {
		return 0, false
	}

	return pedidoID, true
}

func firmaEncuesta(ctx context.Context, id string) string {
	mac := hmac.New(sha256.New, []byte(config.From(ctx).App.Key))
	mac.Write([]byte("encuesta:" + id))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:16])
}
