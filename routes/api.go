package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/me"
	"app/handlers/api/pintokens"
	"app/handlers/api/sucursales"
	"app/handlers/api/tokens"
	"app/handlers/apitokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/login", tokens.Store).Name("api.login")
	route.Post("/login/pin", pintokens.Store).Name("api.login.pin")

	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Post("/logout", tokens.Destroy).Name("api.logout")
		route.Get("/me", me.Show).Name("api.me")

		route.Get("/sucursales", sucursales.Index).Name("api.sucursales.index")
		route.Post("/sucursales", sucursales.Store).Name("api.sucursales.store")
		route.Get("/sucursales/{sucursal}", sucursales.Show).Name("api.sucursales.show")
		route.Put("/sucursales/{sucursal}", sucursales.Update).Name("api.sucursales.update")
		route.Delete("/sucursales/{sucursal}", sucursales.Destroy).Name("api.sucursales.destroy")
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
