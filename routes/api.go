package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/support/buildinfo"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	RegisterPublicListRoutes(route)
}

func version(r *web.Request) *web.Response {
	return web.JSON(map[string]string{
		"name":       config.From(r).App.Name,
		"version":    buildinfo.Version,
		"commit":     buildinfo.Commit,
		"build_time": buildinfo.BuildTime,
	})
}
