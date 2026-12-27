package home

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	publicStatsCacheKey = "home:public_stats"
	publicStatsCacheTTL = 5 * time.Minute
)

func Show(r *web.Request) *web.Response {
	var ranLoader bool
	stats, err := cache.Remember(r, publicStatsCacheKey, publicStatsCacheTTL, func(ctx context.Context) (publicStats, error) {
		ranLoader = true
		return loadPublicStats(ctx)
	})
	if err != nil {
		if ranLoader {
			return web.Fail(err)
		}
		slog.WarnContext(r, "home public stats cache failed, falling back to db", "error", err)
		stats, err = loadPublicStats(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Home", inertia.Props{
		"stats": stats,
	})
}

type publicStats struct {
	ActiveChannels int   `json:"activeChannels"`
	ActiveEntries  int   `json:"activeEntries"`
	TotalRequests  int64 `json:"totalRequests"`
}

func loadPublicStats(ctx context.Context) (publicStats, error) {
	activeChannels, err := model.Query[models.Channel]().
		WhereEq("enabled", true).
		Count(ctx)
	if err != nil {
		return publicStats{}, err
	}

	activeEntries, err := model.Query[models.ListEntry]().
		WhereEq("valid", true).
		Count(ctx)
	if err != nil {
		return publicStats{}, err
	}

	totalRequests, err := db.Table("channels").Sum[int64](ctx, "requests")
	if err != nil {
		return publicStats{}, err
	}

	return publicStats{
		ActiveChannels: activeChannels,
		ActiveEntries:  activeEntries,
		TotalRequests:  totalRequests,
	}, nil
}
