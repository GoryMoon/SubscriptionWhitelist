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
	throttle := middleware.ThrottlePerMinute(60).WithBucket("public-lists")
	group := route.Prefix("/{id}")

	// Go over all formats and mount their canonical slash-separated endpoints.
	for i := range actions.PublicListFormats {
		format := &actions.PublicListFormats[i]
		routeGroup := group.Middleware(publiclists.RecordRateLimits{Format: format}, throttle)
		handler := publiclists.Show(*format)
		routeGroup.Get("/"+string(format.Key), handler)

		// If the format has a legacy alias, mount it as well with the same handler.
		if format.LegacyAlias != "" {
			routeGroup.Get("/"+format.LegacyAlias, handler)
		}
	}

	group.Middleware(publiclists.RecordRateLimits{}, throttle).Fallback(publiclists.InvalidEndpoint)

	route.Get("/", publiclists.NotFound)
	route.Fallback(publiclists.NotFound)
}
