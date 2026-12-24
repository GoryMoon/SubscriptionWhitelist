package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/services"
)

// CleanRequestStatsResult reports how many rows CleanRequestStats pruned from
// the raw and hourly stats tables.
type CleanRequestStatsResult struct {
	RawDeleted    int64
	HourlyDeleted int64
}

// CleanRequestStats deletes expired rows from request_stats and
// request_stats_hourly using the retention windows configured on
// services.Config (default 72h raw / 90d hourly).
func CleanRequestStats(ctx context.Context) (CleanRequestStatsResult, error) {
	cfg := services.From(ctx).Config
	now := date.Now(ctx).UTC()

	rawCutoff := now.Add(-time.Duration(max(1, cfg.RawStatsRetentionHours)) * time.Hour)
	hourlyCutoff := now.Add(-time.Duration(max(1, cfg.HourlyStatsRetentionDays)) * 24 * time.Hour)

	rawDeleted, err := db.Table("request_stats").
		Where("created_at", "<", rawCutoff).
		Delete(ctx)
	if err != nil {
		return CleanRequestStatsResult{}, err
	}

	hourlyDeleted, err := db.Table("request_stats_hourly").
		Where("bucket_hour", "<", hourlyCutoff).
		Delete(ctx)
	if err != nil {
		return CleanRequestStatsResult{}, err
	}

	return CleanRequestStatsResult{
		RawDeleted:    rawDeleted,
		HourlyDeleted: hourlyDeleted,
	}, nil
}
