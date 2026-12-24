package jobs

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/queue"

	"app/actions"
	"app/events"
	"app/models"
)

const activeChannelSyncStaleAfter = 30 * time.Minute

// SyncChannel reconciles Twitch subscriptions for a channel in 100-ID Helix
// batches (up to 550 batches per run), requeueing remaining entries after 5
// minutes under the same SyncRunID. It preserves owner and custom entries as
// well as existing invalidated_at timestamps for the Prime grace period, marks
// token_valid false on Twitch auth failures, tracks progress in sync_runs, and
// broadcasts SubSyncDone on completion.
type SyncChannel struct {
	ChannelID int64
	EntryIDs  []int64 // empty syncs all subscriber entries for the channel
	SyncRunID int64   // 0 starts a new sync_run (skipping if one is already active)
}

func (SyncChannel) JobName() string {
	return "sublist.sync_channel"
}

func (SyncChannel) JobOptions() queue.Options {
	return queue.Options{
		Queue:   QueueSync,
		Tries:   3,
		Backoff: []time.Duration{30 * time.Second, 2 * time.Minute},
		Timeout: 10 * time.Minute,
	}
}

func (j SyncChannel) Handle(ctx context.Context) error {
	// Serialize initial run creation while reusing the active run on retry
	// attempts and letting continuations (SyncRunID > 0) skip this guard.
	runID, skip, err := actions.EnsureChannelSyncRun(
		ctx,
		j.ChannelID,
		j.SyncRunID,
		queue.AttemptOf(ctx).Number(),
		activeChannelSyncStaleAfter,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}
	if skip {
		return queue.Delete()
	}

	res, err := actions.SyncChannelChunk(ctx, j.ChannelID, j.EntryIDs, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		if actions.IsTwitchAuthError(err) {
			ev, ok, recErr := actions.RecordChannelSyncFailure(ctx, j.ChannelID, runID, err, true)
			if recErr != nil {
				slog.WarnContext(ctx, "failed to record channel auth sync failure", "channel_id", j.ChannelID, "sync_run_id", runID, "error", recErr)
			} else if ok {
				if dispErr := event.Dispatch(ctx, ev); dispErr != nil {
					slog.WarnContext(ctx, "failed to broadcast SubSyncDone failure", "channel_id", j.ChannelID, "error", dispErr)
				}
			}
			return queue.Fail(err)
		}
		return err
	}

	if len(res.RemainingEntryIDs) > 0 {
		_, err := queue.OnQueue(QueueSync).
			Delay(actions.SyncChannelContinuationDelay).
			Dispatch(ctx, SyncChannel{
				ChannelID: j.ChannelID,
				EntryIDs:  res.RemainingEntryIDs,
				SyncRunID: runID,
			})
		return err
	}

	if res.Completed {
		return event.Dispatch(ctx, events.SubSyncDone{
			ChannelSqid:    res.ChannelSqid,
			Status:         string(models.SyncStatusSucceeded),
			ItemsProcessed: res.TotalProcessed,
			ItemsChanged:   res.TotalChanged,
			TokenValid:     true,
			FinishedAt:     res.FinishedAt,
		})
	}

	return nil
}

func (j SyncChannel) Failed(ctx context.Context, err error) error {
	// Twitch auth errors were already recorded and flagged permanently in Handle.
	if actions.IsTwitchAuthError(err) {
		return nil
	}

	// Look up the active run when retries exhausted on the initial chunk.
	runID := j.SyncRunID
	if runID == 0 {
		cid := j.ChannelID
		if latest, lookupErr := actions.LatestActiveSyncRunID(ctx, "sync_channel", &cid); lookupErr == nil {
			runID = latest
		}
	}

	ev, ok, recErr := actions.RecordChannelSyncFailure(ctx, j.ChannelID, runID, err, false)
	if recErr != nil {
		return recErr
	}
	if !ok {
		return nil
	}
	return event.Dispatch(ctx, ev)
}
