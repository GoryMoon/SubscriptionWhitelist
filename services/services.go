package services

import (
	"context"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/redis"
	"golang.org/x/sync/singleflight"

	"app/models"
	"app/support/legacyv1"
	"app/support/patreonfilter"
	"app/support/publicid"
)

// PatreonMemberProvider fetches filtered Patreon member full names for a channel.
type PatreonMemberProvider interface {
	FetchMemberNames(ctx context.Context, channel *models.Channel, filter patreonfilter.Filter) ([]string, error)
}

type noopPatreonProvider struct{}

func (noopPatreonProvider) FetchMemberNames(context.Context, *models.Channel, patreonfilter.Filter) ([]string, error) {
	return []string{}, nil
}

type Config struct {
	PrimaryDomain  string
	LegacyDomain   string
	TrustedProxies []string
	AdminUID       string
	LegacyAppKey   string
	HashidsSalt    string
	HashidsLength  int
	LegacyMySQLDSN string
}

type Services struct {
	Config     Config
	IDs        *publicid.Coder
	ListFlight *singleflight.Group
	Patreon    PatreonMemberProvider
	PingRedis  func(ctx context.Context) error
}

func NewConfig(env *config.Env) Config {
	hashidsLen := env.Int("HASHIDS_LENGTH", legacyv1.DefaultHashidsLength)
	if hashidsLen <= 0 {
		hashidsLen = legacyv1.DefaultHashidsLength
	}

	return Config{
		PrimaryDomain:  env.String("PRIMARY_DOMAIN", "sublist.gorymoon.se"),
		LegacyDomain:   env.String("LEGACY_DOMAIN", "whitelist.gorymoon.se"),
		TrustedProxies: env.List("TRUSTED_PROXIES"),
		AdminUID:       env.String("ADMIN_UID", ""),
		LegacyAppKey:   env.String("LEGACY_APP_KEY", ""),
		HashidsSalt:    env.String("HASHIDS_SALT", ""),
		HashidsLength:  hashidsLen,
		LegacyMySQLDSN: env.String("LEGACY_MYSQL_DSN", ""),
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

	return Services{
		Config:     NewConfig(env),
		IDs:        coder,
		ListFlight: new(singleflight.Group),
		Patreon:    noopPatreonProvider{},
		PingRedis:  pingRedis,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
