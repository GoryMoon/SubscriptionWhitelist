package jobs

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/queue"

	"app/actions"
	"app/events"
	"app/models"
	"app/services"
)

// SyncMinecraftUuids refreshes Minecraft usernames via Mojang's sessionserver
// for MinecraftUserIDs (or all minecraft_users when empty). It requeues
// remaining IDs after 11 minutes on the 550-request cap or Mojang 429 under
// the same SyncRunID, marks all affected channels dirty, broadcasts MCSyncDone
// to each, and tracks progress in sync_runs.
type SyncMinecraftUuids struct {
	MinecraftUserIDs []int64 // empty refreshes all rows in minecraft_users
	SyncRunID        int64   // 0 starts a new sync_run
}

func (SyncMinecraftUuids) JobName() string {
	return "sublist.sync_mc_uuids"
}

func (SyncMinecraftUuids) JobOptions() queue.Options {
	return queue.Options{
		Queue:   QueueSync,
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 10 * time.Minute,
	}
}

func (j SyncMinecraftUuids) Handle(ctx context.Context) error {
	runID, err := actions.EnsureSyncRun(ctx, "sync_mc_uuids", nil, j.SyncRunID, queue.AttemptOf(ctx).Number())
	if err != nil {
		return err
	}

	res, err := actions.SyncMinecraftUUIDChunk(ctx, j.MinecraftUserIDs, runID)
	if err != nil {
		return err
	}

	// Enqueue the continuation before broadcasting so a transient broadcast
	// error never causes this chunk's Mojang sessionserver calls to rerun.
	if len(res.RemainingIDs) > 0 {
		if _, err := queue.OnQueue(QueueSync).
			Delay(actions.SyncMinecraftUUIDContinuationDelay).
			Dispatch(ctx, SyncMinecraftUuids{
				MinecraftUserIDs: res.RemainingIDs,
				SyncRunID:        runID,
			}); err != nil {
			return err
		}
	}

	svc := services.From(ctx)
	for _, channelID := range res.AffectedChannelIDs {
		channelSqid, err := svc.IDs.EncodeChannel(channelID)
		if err != nil {
			slog.WarnContext(ctx, "failed to encode channel sqid for MCSyncDone", "channel_id", channelID, "error", err)
			continue
		}
		channelChanged := res.AffectedChannelChanges[channelID]
		if err := event.Dispatch(ctx, events.MCSyncDone{
			ChannelSqid:    channelSqid,
			ItemsProcessed: channelChanged,
			ItemsChanged:   channelChanged,
			FinishedAt:     res.FinishedAt,
		}); err != nil {
			slog.WarnContext(ctx, "failed to broadcast MCSyncDone", "channel_id", channelID, "error", err)
		}
	}

	return nil
}

func (j SyncMinecraftUuids) Failed(ctx context.Context, err error) error {
	// Look up the active run when retries exhausted on the initial chunk.
	runID := j.SyncRunID
	if runID == 0 {
		if latest, lookupErr := actions.LatestActiveSyncRunID(ctx, "sync_mc_uuids", nil); lookupErr == nil {
			runID = latest
		}
	}
	if runID > 0 {
		_, finishErr := actions.FinishSyncRun(ctx, runID, models.SyncStatusFailed, err)
		return finishErr
	}
	return nil
}
