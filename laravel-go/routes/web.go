package routes

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.View("app", nil)
	})
	route.Fallback(func(r *web.Request) *web.Response {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			return web.Abort(404)
		}
		return web.View("app", nil)
	})
}
