package services

import (
	"context"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/redis"
	"golang.org/x/sync/singleflight"

	"app/integrations/mojang"
	"app/integrations/patreon"
	"app/integrations/steam"
	"app/integrations/twitch"
	"app/models"
	"app/support/patreonfilter"
	"app/support/publicid"
)

// PatreonMemberProvider fetches filtered Patreon member full names for a channel.
type PatreonMemberProvider interface {
	FetchMemberNames(ctx context.Context, channel *models.Channel, filter patreonfilter.Filter) ([]string, error)
}

type Config struct {
	PrimaryDomain            string
	LegacyDomain             string
	TrustedProxies           []string
	ContactEmail             string
	RawStatsRetentionHours   int
	HourlyStatsRetentionDays int
}

// SiteURL returns the canonical HTTPS URL for PrimaryDomain, falling back to fallback when unset.
func (c Config) SiteURL(fallback string) string {
	domain := strings.TrimSpace(c.PrimaryDomain)
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimRight(domain, "/")
	if domain != "" {
		return "https://" + domain
	}
	return strings.TrimRight(fallback, "/")
}

type Services struct {
	Config     Config
	IDs        *publicid.Coder
	ListFlight *singleflight.Group
	Twitch     *twitch.Client
	Steam      *steam.Client
	Patreon    PatreonMemberProvider
	PatreonAPI *patreon.Client
	Mojang     *mojang.Client
	PingRedis  func(ctx context.Context) error
}

func NewConfig(env *config.Env) Config {
	return Config{
		PrimaryDomain:            env.String("PRIMARY_DOMAIN", "sublist.gorymoon.se"),
		LegacyDomain:             env.String("LEGACY_DOMAIN", "whitelist.gorymoon.se"),
		TrustedProxies:           env.List("TRUSTED_PROXIES"),
		ContactEmail:             env.String("CONTACT_EMAIL", "whitelist@gorymoon.se"),
		RawStatsRetentionHours:   max(1, env.Int("REQUEST_STATS_RAW_RETENTION_HOURS", 72)),
		HourlyStatsRetentionDays: max(1, env.Int("REQUEST_STATS_HOURLY_RETENTION_DAYS", 90)),
	}
}

func New(env *config.Env, app *laravel.App) Services {
	minLength := env.Int("SQIDS_MIN_LENGTH", int(publicid.DefaultMinLength))
	coder, err := publicid.New(env.String("SQIDS_ALPHABET", ""), minLength)
	if err != nil {
		panic(fmt.Sprintf("services: initialize publicid coder: %v", err))
	}

	usesRedis := strings.EqualFold(env.String("CACHE_STORE", ""), "redis") ||
		strings.EqualFold(env.String("QUEUE_CONNECTION", ""), "redis") ||
		strings.EqualFold(env.String("SESSION_DRIVER", ""), "redis")

	pingRedis := func(ctx context.Context) error {
		if !usesRedis {
			return nil
		}
		return redis.From(ctx).Ping(ctx).Err()
	}

	twitchClient := twitch.NewClient(twitch.Config{
		ClientID:     env.Require("TWITCH_CLIENT_ID"),
		ClientSecret: env.Require("TWITCH_CLIENT_SECRET"),
	})

	steamClient := steam.NewClient(steam.Config{
		APIKey: env.Require("STEAM_API_KEY"),
	})

	patreonClient := patreon.NewClient(patreon.Config{
		ClientID:     env.Require("PATREON_CLIENT_ID"),
		ClientSecret: env.Require("PATREON_CLIENT_SECRET"),
	})

	mojangClient := mojang.NewClient(mojang.Config{})

	return Services{
		Config:     NewConfig(env),
		IDs:        coder,
		ListFlight: new(singleflight.Group),
		Twitch:     twitchClient,
		Steam:      steamClient,
		Patreon:    patreonClient,
		PatreonAPI: patreonClient,
		Mojang:     mojangClient,
		PingRedis:  pingRedis,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
