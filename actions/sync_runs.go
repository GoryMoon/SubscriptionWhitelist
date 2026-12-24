package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/services"
)

// StartSyncRun inserts a running sync_runs record and emits a best-effort
// AdminSyncRunUpdated broadcast for the admin jobs monitor.
func StartSyncRun(ctx context.Context, jobType string, channelID *int64) (*models.SyncRun, error) {
	run := models.SyncRun{
		JobType:   jobType,
		ChannelID: channelID,
		Status:    models.SyncStatusRunning,
		StartedAt: date.Now(ctx).UTC(),
	}
	if err := model.Create(ctx, &run); err != nil {
		return nil, err
	}

	broadcastAdminSyncRun(ctx, &run)
	return &run, nil
}

// EnsureSyncRun reuses syncRunID when provided, reuses the newest running row
// on retry/release attempts (attempt > 1) so retries never orphan duplicate runs,
// and otherwise inserts a new running sync_runs record.
func EnsureSyncRun(ctx context.Context, jobType string, channelID *int64, syncRunID int64, attempt int) (int64, error) {
	if syncRunID > 0 {
		return syncRunID, nil
	}
	if attempt > 1 {
		if latest, err := LatestActiveSyncRunID(ctx, jobType, channelID); err != nil {
			return 0, err
		} else if latest > 0 {
			return latest, nil
		}
	}

	if channelID != nil {
		if _, err := model.Find[models.Channel](ctx, *channelID); err != nil {
			return 0, err
		}
	}

	run, err := StartSyncRun(ctx, jobType, channelID)
	if err != nil {
		return 0, err
	}
	return run.ID, nil
}

// EnsureChannelSyncRun serializes initial sync_channel run creation under a
// cache lock. On retry attempts (attempt > 1) it reuses the active run instead
// of treating it as a duplicate; on fresh attempts (attempt <= 1) it returns
// skip=true when a non-stale run is already active.
func EnsureChannelSyncRun(ctx context.Context, channelID, syncRunID int64, attempt int, staleAfter time.Duration) (int64, bool, error) {
	if syncRunID > 0 {
		return syncRunID, false, nil
	}

	var runID int64
	var skip bool
	lock := cache.Lock(fmt.Sprintf("sync:channel:start:%d", channelID), 15*time.Second)
	err := lock.BlockRun(ctx, 5*time.Second, func(lockCtx context.Context) error {
		cid := channelID
		if attempt > 1 {
			latest, err := LatestActiveSyncRunID(lockCtx, "sync_channel", &cid)
			if err != nil {
				return err
			}
			if latest > 0 {
				runID = latest
				return nil
			}
		} else {
			active, err := hasActiveChannelSyncRun(lockCtx, channelID, staleAfter)
			if err != nil {
				return err
			}
			if active {
				skip = true
				return nil
			}
		}

		if _, err := model.Find[models.Channel](lockCtx, channelID); err != nil {
			return err
		}

		run, err := StartSyncRun(lockCtx, "sync_channel", &cid)
		if err != nil {
			return err
		}
		runID = run.ID
		return nil
	})
	if err != nil {
		return 0, false, err
	}

	return runID, skip, nil
}

// AddSyncRunProgress atomically adds processed and changed counts to an
// existing sync_runs row so multi-chunk continuation jobs accumulate safely
// without read-modify-write races.
func AddSyncRunProgress(ctx context.Context, runID int64, processedDelta, changedDelta int) (*models.SyncRun, error) {
	if processedDelta != 0 {
		if _, err := db.Table("sync_runs").WhereEq("id", runID).Increment(ctx, "items_processed", processedDelta); err != nil {
			return nil, err
		}
	}
	if changedDelta != 0 {
		if _, err := db.Table("sync_runs").WhereEq("id", runID).Increment(ctx, "items_changed", changedDelta); err != nil {
			return nil, err
		}
	}

	run, err := model.Find[models.SyncRun](ctx, runID)
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// FinishSyncRun marks a sync_runs row as succeeded or failed, records any error
// message and finished_at timestamp, and broadcasts AdminSyncRunUpdated.
func FinishSyncRun(ctx context.Context, runID int64, status models.SyncStatus, runErr error) (*models.SyncRun, error) {
	run, err := model.Find[models.SyncRun](ctx, runID)
	if err != nil {
		return nil, err
	}

	finishedAt := date.Now(ctx).UTC()
	var errMsg *string
	if runErr != nil {
		s := runErr.Error()
		errMsg = &s
	}

	if err := model.Update(ctx, &run, db.Values{
		"status":      status,
		"error":       errMsg,
		"finished_at": finishedAt,
	}); err != nil {
		return nil, err
	}

	broadcastAdminSyncRun(ctx, &run)
	return &run, nil
}

// LatestActiveSyncRunID returns the newest running sync_runs ID matching
// jobType and channelID (nil matches global runs where channel_id IS NULL), or
// 0 when none exists. Job Failed hooks use this when j.SyncRunID is 0.
func LatestActiveSyncRunID(ctx context.Context, jobType string, channelID *int64) (int64, error) {
	q := model.Query[models.SyncRun]().
		WhereEq("job_type", jobType).
		WhereEq("status", models.SyncStatusRunning).
		OrderByDesc("id")
	if channelID == nil {
		q = q.WhereNull("channel_id")
	} else {
		q = q.WhereEq("channel_id", *channelID)
	}

	run, err := q.First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	return run.ID, nil
}

// hasActiveChannelSyncRun reports whether channelID already has a running
// sync_channel run started within staleAfter, preventing duplicate concurrent
// syncs while allowing crashed/stale runs to be replaced.
func hasActiveChannelSyncRun(ctx context.Context, channelID int64, staleAfter time.Duration) (bool, error) {
	cutoff := date.Now(ctx).UTC().Add(-staleAfter)
	count, err := model.Query[models.SyncRun]().
		WhereEq("job_type", "sync_channel").
		WhereEq("channel_id", channelID).
		WhereEq("status", models.SyncStatusRunning).
		Where("started_at", ">=", cutoff).
		Count(ctx)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// broadcastAdminSyncRun emits AdminSyncRunUpdated on a best-effort basis so a
// temporary broadcast or Sqid encoding failure never fails the sync itself.
func broadcastAdminSyncRun(ctx context.Context, run *models.SyncRun) {
	var channelSqid string
	if run.ChannelID != nil {
		if encoded, err := services.From(ctx).IDs.EncodeChannel(*run.ChannelID); err == nil {
			channelSqid = encoded
		} else {
			slog.WarnContext(ctx, "failed to encode channel sqid for AdminSyncRunUpdated", "channel_id", *run.ChannelID, "error", err)
		}
	}

	var errMsg string
	if run.Error != nil {
		errMsg = *run.Error
	}

	err := event.Dispatch(ctx, events.AdminSyncRunUpdated{
		SyncRunID:      run.ID,
		JobType:        run.JobType,
		ChannelSqid:    channelSqid,
		Status:         string(run.Status),
		ItemsProcessed: run.ItemsProcessed,
		ItemsChanged:   run.ItemsChanged,
		Error:          errMsg,
		StartedAt:      run.StartedAt,
		FinishedAt:     run.FinishedAt,
	})
	if err != nil {
		slog.WarnContext(ctx, "failed to broadcast AdminSyncRunUpdated", "sync_run_id", run.ID, "error", err)
	}
}
