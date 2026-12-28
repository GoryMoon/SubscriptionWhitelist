package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/about"
	"app/handlers/authflow"
	"app/handlers/channelinvite"
	"app/handlers/dashboard"
	"app/handlers/home"
	"app/handlers/legal"
	"app/handlers/patreon"
	"app/handlers/profile"
	"app/handlers/steam"
	"app/handlers/subscriber"
	"app/policies"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home").
		WithHead(head.Head{Title: "Sublist", TitleTemplate: "%s"})
	route.Get("/about", about.Show).Name("about").
		WithHead(head.Head{Title: "About"})
	route.Get("/privacy", legal.Privacy).Name("privacy").
		WithHead(head.Head{Title: "Privacy Policy"})
	route.Get("/terms", legal.Terms).Name("terms").
		WithHead(head.Head{Title: "Terms of Service"})
	route.Get("/privacy-tos", legal.LegacyRedirect).Name("privacy.legacy")
	route.Get("/channel/{channel}", channelinvite.Show).Name("channel.invite").
		WithHead(head.Head{Title: "Join Allowlist"})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authflow.Show).Name("login").
			WithHead(head.Head{Title: "Sign In"})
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
		route.Get("/dashboard", dashboard.Show).Name("dashboard").
			WithHead(head.Head{Title: "Dashboard"})

		route.Post("/channel/{channel}", channelinvite.Store).Name("channel.invite.store")

		route.Get("/subscriber", subscriber.Index).Name("subscriber").
			WithHead(head.Head{Title: "Subscriber"})
		route.Middleware(middleware.ThrottlePerMinute(30).WithBucket("channel-search")).
			Get("/subscriber/channels/search", subscriber.SearchChannels).Name("subscriber.channels.search")
		route.Middleware(middleware.ThrottlePerMinute(10).WithBucket("subscriber-recheck")).
			Post("/subscriber/recheck", subscriber.Recheck).Name("subscriber.recheck")
		route.Patch("/subscriber/entries/{entry}", subscriber.Update).Name("subscriber.entries.update")
		route.Delete("/subscriber/entries/{entry}", subscriber.Destroy).Name("subscriber.entries.destroy")
		route.Post("/subscriber/entries/{entry}/steam", subscriber.LinkSteam).Name("subscriber.entries.steam.link")
		route.Delete("/subscriber/entries/{entry}/steam", subscriber.UnlinkSteam).Name("subscriber.entries.steam.unlink")

		route.Get("/profile", profile.Show).Name("profile").
			WithHead(head.Head{Title: "Profile"})
		route.Middleware(middleware.ThrottlePerMinute(5).WithBucket("profile-export")).
			Get("/profile/export", profile.Export).Name("profile.export")
		route.Delete("/profile", profile.Destroy).Name("profile.delete")

		route.Middleware(policies.RequireBroadcaster{}).Group(func(route *routing.Router) {
			route.Get("/profile/patreon/campaigns", patreon.Campaigns).Name("patreon.campaigns.view").
				WithHead(head.Head{Title: "Select Patreon Campaign"})
			route.Post("/profile/patreon/campaigns", patreon.SelectCampaign).Name("patreon.campaigns.set")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
