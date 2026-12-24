package bootstrap

import (
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/domains"
	"app/support/sliceutil"
)

func Options() laravel.Options {
	var appCfg services.Config

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			appCfg = services.NewConfig(env)
			if redisQueue, ok := cfg.Queue.Connections["redis"]; ok {
				redisQueue.BlockFor = 5 * time.Second
				cfg.Queue.Connections["redis"] = redisQueue
			}
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Bare:     routes.Bare,
			Channels: routes.Channels,
			Health:   "/health",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = appCfg.TrustedProxies
			m.Global.Append(domains.LegacyDomainRedirect{})
			m.Replace(middleware.HandleCORS{Paths: []string{"api/*", "list/*"}})

			if cfg.App.Env == config.Production {
				m.Remove(middleware.TrustHosts{})
				m.Global.Prepend(domains.TrustHosts{
					Hosts: trustedHosts(cfg.App.URL, appCfg.PrimaryDomain, appCfg.LegacyDomain),
				})
			}

			m.Web.Append(auth.Session[models.TwitchUser]{Username: "uid"})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"error":  r.Session().Get("error"),
		"auth": inertia.Props{
			"user": models.CurrentUser(r),
		},
	}, nil
}

func trustedHosts(appURL, primaryDomain, legacyDomain string) []string {
	candidates := make([]string, 0, 3)
	if parsed, err := url.Parse(appURL); err == nil {
		candidates = append(candidates, strings.ToLower(parsed.Hostname()))
	}
	candidates = append(candidates, strings.ToLower(primaryDomain), strings.ToLower(legacyDomain))
	return sliceutil.UniqueStrings(candidates)
}
