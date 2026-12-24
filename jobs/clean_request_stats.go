package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

// CleanRequestStats prunes expired rows from request_stats and
// request_stats_hourly based on configured retention windows and records the
// deleted totals in sync_runs.
type CleanRequestStats struct{}

func (CleanRequestStats) JobName() string {
	return "sublist.clean_request_stats"
}

func (CleanRequestStats) JobOptions() queue.Options {
	return queue.Options{
		Queue:   QueueSync,
		Tries:   2,
		Timeout: 5 * time.Minute,
	}
}

func (CleanRequestStats) Handle(ctx context.Context) error {
	run, err := actions.StartSyncRun(ctx, "clean_request_stats", nil)
	if err != nil {
		return err
	}

	res, err := actions.CleanRequestStats(ctx)
	if err != nil {
		_, _ = actions.FinishSyncRun(ctx, run.ID, models.SyncStatusFailed, err)
		return err
	}

	totalDeleted := int(res.RawDeleted + res.HourlyDeleted)
	if _, err := actions.AddSyncRunProgress(ctx, run.ID, totalDeleted, totalDeleted); err != nil {
		return err
	}
	_, err = actions.FinishSyncRun(ctx, run.ID, models.SyncStatusSucceeded, nil)
	return err
}
