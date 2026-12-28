package legal

import (
	"encoding/base64"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Privacy(r *web.Request) *web.Response {
	cfg := services.From(r).Config
	encodedEmail := base64.StdEncoding.EncodeToString([]byte(cfg.ContactEmail))

	return inertia.Render("legal/Privacy", inertia.Props{
		"siteUrl":                  cfg.SiteURL(config.From(r).App.URL),
		"contactEmailEncoded":      encodedEmail,
		"rawStatsRetentionHours":   cfg.RawStatsRetentionHours,
		"hourlyStatsRetentionDays": cfg.HourlyStatsRetentionDays,
	})
}

func Terms(r *web.Request) *web.Response {
	cfg := services.From(r).Config
	encodedEmail := base64.StdEncoding.EncodeToString([]byte(cfg.ContactEmail))

	return inertia.Render("legal/Terms", inertia.Props{
		"siteUrl":             cfg.SiteURL(config.From(r).App.URL),
		"contactEmailEncoded": encodedEmail,
	})
}

func LegacyRedirect(*web.Request) *web.Response {
	return web.RedirectRoute("privacy").WithStatus(http.StatusMovedPermanently)
}
