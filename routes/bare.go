package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/health"
)

func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/health/ready", health.Ready)

	route.Prefix("/list").JSON().Group(func(lists *routing.Router) {
		registerPublicListRoutes(lists)
	})
}
