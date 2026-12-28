package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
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
		Head: head.Config{
			Defaults: head.Head{
				TitleTemplate: "%s - Sublist",
				Description:   "Automated Twitch subscriber and Patreon allowlists for Minecraft, Steam, and custom game servers.",
				Canonical:     head.CurrentURL(),
				Type:          "website",
				SiteName:      "Sublist",
				TwitterCard:   "summary",
			},
			Errors: func(status int) head.Head {
				desc := "Something went wrong while loading this page."
				if status == http.StatusNotFound {
					desc = "The page you are looking for could not be found."
				}
				return head.Head{
					Robots:      "noindex, follow",
					Description: desc,
				}
			},
		},
		Errors: web.Errors{
			Render: renderError,
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.TrustedProxies = appCfg.TrustedProxies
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
		Searchable: []any{models.TwitchUser{}},

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

type sharedUser struct {
	Sqid                 string            `json:"sqid"`
	UID                  string            `json:"uid"`
	Name                 string            `json:"name"`
	DisplayName          string            `json:"displayName"`
	AvatarURL            *string           `json:"avatarUrl"`
	BroadcasterType      string            `json:"broadcasterType"`
	Role                 models.GlobalRole `json:"role"`
	IsBroadcaster        bool              `json:"isBroadcaster"`
	IsAdmin              bool              `json:"isAdmin"`
	HasPatreon           bool              `json:"hasPatreon"`
	PatreonNeedsCampaign bool              `json:"patreonNeedsCampaign"`
	OwnedChannelSqid     *string           `json:"ownedChannelSqid"`
	ChannelTokenInvalid  bool              `json:"channelTokenInvalid"`
}

func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "Your session expired. Please try again.")
	}
	return nil
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"error":     r.Session().Get("error"),
		"auth.user": inertia.Lazy(buildSharedUser),
	}, nil
}

func buildSharedUser(ctx context.Context) (*sharedUser, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil, nil
	}

	ids := services.From(ctx).IDs
	sqid, err := ids.EncodeUser(user.ID)
	if err != nil {
		return nil, err
	}

	dto := &sharedUser{
		Sqid:            sqid,
		UID:             user.UID,
		Name:            user.Name,
		DisplayName:     user.DisplayName,
		AvatarURL:       user.AvatarURL,
		BroadcasterType: user.BroadcasterType,
		Role:            user.Role,
		IsBroadcaster:   user.IsBroadcaster(),
		IsAdmin:         user.IsAdmin(),
	}

	if dto.IsBroadcaster {
		if err := model.LoadMissing(ctx, user, "patreon", "owned_channel"); err != nil {
			return nil, err
		}
		if user.Patreon != nil {
			dto.HasPatreon = true
			dto.PatreonNeedsCampaign = user.Patreon.CampaignID == nil || *user.Patreon.CampaignID == ""
		}
		if user.OwnedChannel != nil {
			chSqid, err := ids.EncodeChannel(user.OwnedChannel.ID)
			if err != nil {
				return nil, err
			}
			dto.OwnedChannelSqid = &chSqid
			dto.ChannelTokenInvalid = !user.OwnedChannel.TokenValid
		}
	}

	return dto, nil
}

func trustedHosts(appURL, primaryDomain, legacyDomain string) []string {
	candidates := make([]string, 0, 3)
	if parsed, err := url.Parse(appURL); err == nil {
		candidates = append(candidates, strings.ToLower(parsed.Hostname()))
	}
	candidates = append(candidates, strings.ToLower(primaryDomain), strings.ToLower(legacyDomain))
	return sliceutil.UniqueStrings(candidates)
}
