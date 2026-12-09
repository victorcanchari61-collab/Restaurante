package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/envivo"
	"app/models"
)

func Channels(channel *routing.Channels) {
	// Solo dice qué módulo cambió; cada pantalla vuelve a pedir lo suyo con sus permisos.
	channel.Private(envivo.Canal, func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})
}
