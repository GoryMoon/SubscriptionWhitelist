package feature_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"app/services"
	"app/tests"
)

func TestHealthAndReadyEndpoints(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/health").AssertOK()

	client.Get("/health/ready").AssertOK().AssertJSON(map[string]any{
		"status": "ok",
		"checks": map[string]string{
			"postgres": "ok",
			"redis":    "ok",
		},
	})

	services.From(ctx).PingRedis = func(context.Context) error {
		return errors.New("redis down")
	}

	client.Get("/health/ready").AssertStatus(http.StatusServiceUnavailable).AssertJSON(map[string]any{
		"status": "error",
		"checks": map[string]string{
			"postgres": "ok",
			"redis":    "error",
		},
	})
}
