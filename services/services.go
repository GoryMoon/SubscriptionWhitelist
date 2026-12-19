package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/legacyv1"
	"app/support/publicid"
)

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
	Config Config
	IDs    *publicid.Coder
}

func New(env *config.Env, app *laravel.App) Services {
	minLength := parseIntDefault(env.String("SQIDS_MIN_LENGTH", "10"), int(publicid.DefaultMinLength))
	coder, err := publicid.New(env.String("SQIDS_ALPHABET", ""), minLength)
	if err != nil {
		panic(fmt.Sprintf("services: initialize publicid coder: %v", err))
	}

	return Services{
		Config: Config{
			PrimaryDomain:  strings.TrimSpace(env.String("PRIMARY_DOMAIN", "sublist.gorymoon.se")),
			LegacyDomain:   strings.TrimSpace(env.String("LEGACY_DOMAIN", "whitelist.gorymoon.se")),
			TrustedProxies: splitCSV(env.String("TRUSTED_PROXIES", "")),
			AdminUID:       strings.TrimSpace(env.String("ADMIN_UID", "")),
			LegacyAppKey:   strings.TrimSpace(env.String("LEGACY_APP_KEY", "")),
			HashidsSalt:    env.String("HASHIDS_SALT", ""),
			HashidsLength:  parseIntDefault(env.String("HASHIDS_LENGTH", "21"), legacyv1.DefaultHashidsLength),
			LegacyMySQLDSN: strings.TrimSpace(env.String("LEGACY_MYSQL_DSN", "")),
		},
		IDs: coder,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func parseIntDefault(raw string, fallback int) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return fallback
	}

	return v
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}

	return out
}
