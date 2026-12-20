package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/actions"
	"app/handlers/publiclists"
)

// RegisterPublicListRoutes mounts all 17 canonical slash-separated endpoints and
// all legacy underscore aliases under the given router prefix (/api or /list).
func RegisterPublicListRoutes(route *routing.Router) {
	group := route.Prefix("/{id}").Middleware(middleware.ThrottlePerMinute(60).WithBucket("public-lists"))

	// Go over all formats and mount their canonical slash-separated endpoints.
	for _, format := range actions.PublicListFormats {
		handler := publiclists.Show(format)
		group.Get("/"+string(format.Key), handler)

		// If the format has a legacy alias, mount it as well with the same handler.
		if format.LegacyAlias != "" {
			group.Get("/"+format.LegacyAlias, handler)
		}
	}

	group.Fallback(publiclists.InvalidEndpoint)

	route.Get("/", publiclists.NotFound)
	route.Fallback(publiclists.NotFound)
}
