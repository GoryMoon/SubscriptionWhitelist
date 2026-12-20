package routes

import (
	"go.laravel.com/routing"

	"app/actions"
	"app/handlers/publiclists"
)

// RegisterPublicListRoutes mounts all 17 canonical slash-separated endpoints and
// all legacy underscore aliases under the given router prefix (/api or /list).
func RegisterPublicListRoutes(route *routing.Router) {
	group := route.Prefix("/{id}").Middleware(publiclists.PublicListThrottle{})

	for _, format := range actions.PublicListFormats {
		handler := publiclists.Show(format)
		group.Get("/"+string(format.Key), handler)
		if format.LegacyAlias != "" {
			group.Get("/"+format.LegacyAlias, handler)
		}
	}

	group.Fallback(publiclists.InvalidEndpoint)

	route.Get("/", publiclists.NotFound)
	route.Fallback(publiclists.NotFound)
}
