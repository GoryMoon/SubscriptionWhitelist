package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/authflow"
	"app/handlers/dashboard"
	"app/handlers/patreon"
	"app/handlers/profile"
	"app/handlers/steam"
	"app/handlers/welcome"
	"app/policies"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authflow.Show).Name("login")
	})

	route.Prefix("/auth").Group(func(route *routing.Router) {
		route.Get("/twitch/redirect", authflow.Authorize).Name("auth.twitch.redirect")
		route.Get("/twitch/callback", authflow.TokenCallback).Name("auth.twitch.callback")

		route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
			route.Post("/logout", authflow.Destroy).Name("auth.logout")

			route.Get("/steam/link", steam.Link).Name("auth.steam.link")
			route.Get("/steam/callback", steam.Handle).Name("auth.steam.callback")
			route.Delete("/steam/unlink", steam.Unlink).Name("auth.steam.unlink")

			route.Middleware(policies.RequireBroadcaster{}).Group(func(route *routing.Router) {
				route.Get("/patreon/link", patreon.Link).Name("auth.patreon.link")
				route.Get("/patreon/callback", patreon.Handle).Name("auth.patreon.callback")
				route.Delete("/patreon/unlink", patreon.Unlink).Name("auth.patreon.unlink")
			})
		})
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Get("/profile", profile.Show).Name("profile")
		route.Delete("/profile", profile.Destroy).Name("profile.delete")

		route.Middleware(policies.RequireBroadcaster{}).Group(func(route *routing.Router) {
			route.Get("/profile/patreon/campaigns", patreon.Campaigns).Name("patreon.campaigns.view")
			route.Post("/profile/patreon/campaigns", patreon.SelectCampaign).Name("patreon.campaigns.set")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
