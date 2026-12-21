package services_test

import (
	"strings"
	"testing"

	"go.laravel.com/config"

	"app/services"
)

func TestNewRequiresIntegrationCredentials(t *testing.T) {
	required := []string{
		"TWITCH_CLIENT_ID",
		"TWITCH_CLIENT_SECRET",
		"STEAM_API_KEY",
		"PATREON_CLIENT_ID",
		"PATREON_CLIENT_SECRET",
	}

	t.Run("missing credentials fail env validation", func(t *testing.T) {
		env := config.NewEnv(map[string]string{})
		_ = services.New(env, nil)

		err := env.Err()
		if err == nil {
			t.Fatal("expected env.Err() to report missing integration credentials")
		}
		msg := err.Error()
		for _, name := range required {
			if !strings.Contains(msg, name) {
				t.Errorf("expected env.Err() to mention %s, got: %s", name, msg)
			}
		}
	})

	t.Run("present credentials pass env validation", func(t *testing.T) {
		vars := make(map[string]string, len(required))
		for _, name := range required {
			vars[name] = "test-value"
		}
		env := config.NewEnv(vars)
		_ = services.New(env, nil)

		if err := env.Err(); err != nil {
			t.Fatalf("unexpected env.Err(): %v", err)
		}
	})
}
