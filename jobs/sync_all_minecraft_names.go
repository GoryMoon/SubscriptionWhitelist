package jobs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/queue"

	"app/actions"
	"app/events"
	"app/integrations/mojang"
	"app/models"
)

// SyncAllMinecraftNames batch-resolves Minecraft profiles (10 names per Mojang
// request) for a channel's EntryIDs, or all unlinked entries when empty. It
// releases for 1 minute on Mojang 429, marks the channel dirty on changes,
// tracks progress in sync_runs, and broadcasts MCSyncDone.
type SyncAllMinecraftNames struct {
	ChannelID int64
	EntryIDs  []int64 // empty resolves all entries with minecraft_id IS NULL
	SyncRunID int64   // 0 starts a new sync_run
}

func (SyncAllMinecraftNames) JobName() string {
	return "sublist.sync_all_mc_names"
}

func (SyncAllMinecraftNames) JobOptions() queue.Options {
	return queue.Options{
		Queue:     QueueSync,
		RetryFor:  30 * time.Minute,
		MaxErrors: 3,
		Timeout:   5 * time.Minute,
	}
}

func (j SyncAllMinecraftNames) Handle(ctx context.Context) error {
	cid := j.ChannelID
	runID, err := actions.EnsureSyncRun(ctx, "sync_all_mc_names", &cid, j.SyncRunID, queue.AttemptOf(ctx).Number())
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}

	res, err := actions.SyncChannelMinecraftNames(ctx, j.ChannelID, j.EntryIDs, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if errors.Is(err, mojang.ErrRateLimited) {
		return queue.Release(time.Minute)
	}
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.MCSyncDone{
		ChannelSqid:    res.ChannelSqid,
		ItemsProcessed: res.Processed,
		ItemsChanged:   res.Changed,
		FinishedAt:     res.FinishedAt,
	})
}

func (j SyncAllMinecraftNames) Failed(ctx context.Context, err error) error {
	// Look up the active run when retries exhausted on the initial attempt.
	runID := j.SyncRunID
	if runID == 0 {
		cid := j.ChannelID
		if latest, lookupErr := actions.LatestActiveSyncRunID(ctx, "sync_all_mc_names", &cid); lookupErr == nil {
			runID = latest
		}
	}
	if runID > 0 {
		_, finishErr := actions.FinishSyncRun(ctx, runID, models.SyncStatusFailed, err)
		return finishErr
	}
	return nil
}
