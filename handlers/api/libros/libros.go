package libros

import (
	"bytes"

	"go.laravel.com/web"

	"app/handlers/libros"
)

// Show descarga el libro (ventas o compras) del periodo como archivo, igual que la web.
func Show(r *web.Request) *web.Response {
	descarga, fail := libros.Generar(r)
	if fail != nil {
		return fail
	}

	return web.Attachment(descarga.Nombre, bytes.NewReader(descarga.Contenido))
}
