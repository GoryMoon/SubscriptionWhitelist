package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":               "testing",
			"APP_DEBUG":             "true",
			"BCRYPT_ROUNDS":         "4",
			"BROADCAST_CONNECTION":  "discard",
			"CACHE_STORE":           "memory",
			"FEATURE_STORE":         "memory",
			"INERTIA_SSR":           "false",
			"MAIL_MAILER":           "log",
			"OTEL_SDK_DISABLED":     "true",
			"QUEUE_CONNECTION":      "sync",
			"SEARCH_ENGINE":         "database",
			"SESSION_DRIVER":        "memory",
			"SMS_SENDER":            "log",
			"WORKFLOW_STORE":        "memory",
			"TWITCH_CLIENT_ID":      "test-twitch-client",
			"TWITCH_CLIENT_SECRET":  "test-twitch-secret",
			"STEAM_API_KEY":         "test-steam-key",
			"PATREON_CLIENT_ID":     "test-patreon-client",
			"PATREON_CLIENT_SECRET": "test-patreon-secret",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
