package health

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/services"
)

const readinessTimeout = 2 * time.Second

func Ready(r *web.Request) *web.Response {
	checkCtx, cancel := context.WithTimeout(r, readinessTimeout)
	defer cancel()

	checks := map[string]string{
		"postgres": "ok",
		"redis":    "ok",
	}
	ready := true

	if _, err := db.SelectOne[int](checkCtx, "SELECT 1"); err != nil {
		checks["postgres"] = "error"
		ready = false
	}

	if ping := services.From(r).PingRedis; ping != nil {
		if err := ping(checkCtx); err != nil {
			checks["redis"] = "error"
			ready = false
		}
	}

	status := "ok"
	code := http.StatusOK
	if !ready {
		status = "error"
		code = http.StatusServiceUnavailable
	}

	return web.JSON(map[string]any{
		"status": status,
		"checks": checks,
	}).WithStatus(code)
}
