package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/pinsessions"
	"app/handlers/sessions"
	"app/handlers/sucursales"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Post("/login/pin", pinsessions.Store).Name("login.pin")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.RedirectRoute("dashboard")
		})
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/sucursales", sucursales.Index).Name("sucursales.index")
		route.Post("/sucursales", sucursales.Store).Name("sucursales.store")
		route.Put("/sucursales/{sucursal}", sucursales.Update).Name("sucursales.update")
		route.Delete("/sucursales/{sucursal}", sucursales.Destroy).Name("sucursales.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
