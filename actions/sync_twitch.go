package actions

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/integrations/twitch"
	"app/models"
	"app/services"
)

var (
	// SyncChannelBatchSize is the number of Twitch user IDs checked per Helix
	// subscriptions request. Overridden only in tests.
	SyncChannelBatchSize = twitch.MaxSubscriptionUserIDs
	// SyncChannelMaxBatchesPerRun caps Helix calls per job invocation before
	// requeueing remaining entries. Overridden only in tests.
	SyncChannelMaxBatchesPerRun = 550
	// SyncChannelContinuationDelay is the wait before a follow-up chunk runs.
	SyncChannelContinuationDelay = 5 * time.Minute
)

// SyncChannelChunkResult summarizes one chunk of SyncChannelChunk and reports
// any remaining entry IDs to requeue for continuation.
type SyncChannelChunkResult struct {
	ChannelSqid       string
	Processed         int
	Changed           int
	TotalProcessed    int
	TotalChanged      int
	RemainingEntryIDs []int64
	Completed         bool
	FinishedAt        time.Time
}

// SyncUserResult reports how many entries SyncUserSubscriptions checked and
// which channels had validity changes marked dirty.
type SyncUserResult struct {
	Checked         int
	Changed         int
	AffectedChannel []int64
}

// ChannelIDsForSyncOption returns IDs of enabled, auto-syncing channels with an
// owner matching the given cadence, ordered deterministically by ID.
func ChannelIDsForSyncOption(ctx context.Context, option models.SyncOption) ([]int64, error) {
	return db.Table("channels").
		WhereEq("enabled", true).
		WhereEq("auto_sync", true).
		WhereEq("sync_option", string(option)).
		WhereNotNull("owner_user_id").
		OrderBy("id").
		Pluck[int64](ctx, "id")
}

// IsTwitchAuthError reports whether err indicates a missing, revoked, or
// unrefreshable Twitch credential that should not be retried automatically.
func IsTwitchAuthError(err error) bool {
	return errors.Is(err, twitch.ErrUnauthorized) ||
		errors.Is(err, twitch.ErrMissingToken) ||
		errors.Is(err, twitch.ErrMissingRefreshToken) ||
		errors.Is(err, twitch.ErrTokenRefreshFailed) ||
		errors.Is(err, twitch.ErrMissingChannelOwner)
}

// SyncChannelChunk reconciles up to SyncChannelMaxBatchesPerRun batches of a
// channel's Twitch subscriber entries against Helix. Custom entries (user_id IS
// NULL) are excluded. Remaining entry IDs are returned once the batch cap is
// reached so the caller can schedule a delayed continuation under syncRunID.
func SyncChannelChunk(ctx context.Context, channelID int64, entryIDs []int64, syncRunID int64) (SyncChannelChunkResult, error) {
	ch, err := model.Find[models.Channel](ctx, channelID)
	if err != nil {
		return SyncChannelChunkResult{}, err
	}
	if err := model.Load(ctx, &ch, "owner"); err != nil {
		return SyncChannelChunkResult{}, err
	}
	if ch.Owner == nil {
		return SyncChannelChunkResult{}, twitch.ErrMissingChannelOwner
	}

	// Restrict to subscriber entries (user_id IS NOT NULL) so custom entries are
	// never invalidated by Twitch sync. Treat empty entryIDs as "all" because
	// encoding/json/v2 round-trips nil slices as [] across queues.
	q := model.Query[models.ListEntry]().
		WhereEq("channel_id", ch.ID).
		WhereNotNull("user_id").
		OrderBy("id").
		With("user")
	if len(entryIDs) > 0 {
		q = q.WhereIn("id", entryIDs)
	}

	entries, err := q.Get(ctx)
	if err != nil {
		return SyncChannelChunkResult{}, err
	}

	now := date.Now(ctx).UTC()
	batchSize := max(1, SyncChannelBatchSize)
	maxEntries := batchSize * max(1, SyncChannelMaxBatchesPerRun)

	var remaining []int64
	if len(entries) > maxEntries {
		remaining = make([]int64, len(entries)-maxEntries)
		for i, e := range entries[maxEntries:] {
			remaining[i] = e.ID
		}
		entries = entries[:maxEntries]
	}

	processed, changed := 0, 0
	for batch := range slices.Chunk(entries, batchSize) {
		bp, bc, err := syncChannelBatch(ctx, &ch, batch, now)
		processed += bp
		changed += bc
		if err != nil {
			// Persist earlier batch updates in this chunk before failing/retrying.
			// Only add processed on permanent auth failure so transient retries
			// don't double-count items_processed when the chunk reruns.
			if changed > 0 {
				_ = markChannelsDirty(ctx, []int64{ch.ID})
			}
			processedDelta := 0
			if IsTwitchAuthError(err) {
				processedDelta = processed
			}
			if syncRunID > 0 && (processedDelta > 0 || changed > 0) {
				_, _ = AddSyncRunProgress(ctx, syncRunID, processedDelta, changed)
			}
			return SyncChannelChunkResult{}, err
		}
	}

	if changed > 0 {
		if err := markChannelsDirty(ctx, []int64{ch.ID}); err != nil {
			return SyncChannelChunkResult{}, err
		}
	}

	totalProcessed, totalChanged := processed, changed
	if syncRunID > 0 {
		run, err := AddSyncRunProgress(ctx, syncRunID, processed, changed)
		if err != nil {
			return SyncChannelChunkResult{}, err
		}
		totalProcessed, totalChanged = run.ItemsProcessed, run.ItemsChanged
	}

	completed := len(remaining) == 0
	var finishedAt time.Time
	if completed {
		finishedAt = date.Now(ctx).UTC()
		if err := model.Update(ctx, &ch, db.Values{
			"token_valid":     true,
			"last_synced_at":  finishedAt,
			"last_sync_error": nil,
		}); err != nil {
			return SyncChannelChunkResult{}, err
		}
		if syncRunID > 0 {
			run, err := FinishSyncRun(ctx, syncRunID, models.SyncStatusSucceeded, nil)
			if err != nil {
				return SyncChannelChunkResult{}, err
			}
			totalProcessed, totalChanged = run.ItemsProcessed, run.ItemsChanged
		}
	}

	channelSqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		return SyncChannelChunkResult{}, err
	}

	return SyncChannelChunkResult{
		ChannelSqid:       channelSqid,
		Processed:         processed,
		Changed:           changed,
		TotalProcessed:    totalProcessed,
		TotalChanged:      totalChanged,
		RemainingEntryIDs: remaining,
		Completed:         completed,
		FinishedAt:        finishedAt,
	}, nil
}

// RecordChannelSyncFailure stores last_sync_error on the channel (and flips
// token_valid=false when markTokenInvalid is true), finishes syncRunID as
// failed, and returns the SubSyncDone payload for the caller to broadcast.
// ok is false if the channel no longer exists.
func RecordChannelSyncFailure(ctx context.Context, channelID, syncRunID int64, syncErr error, markTokenInvalid bool) (events.SubSyncDone, bool, error) {
	now := date.Now(ctx).UTC()
	errText := ""
	if syncErr != nil {
		errText = syncErr.Error()
	}

	ch, err := model.Find[models.Channel](ctx, channelID)
	if errors.Is(err, sql.ErrNoRows) {
		if syncRunID > 0 {
			_, _ = FinishSyncRun(ctx, syncRunID, models.SyncStatusFailed, syncErr)
		}
		return events.SubSyncDone{}, false, nil
	}
	if err != nil {
		return events.SubSyncDone{}, false, err
	}

	values := db.Values{
		"last_sync_error": errText,
	}
	if markTokenInvalid {
		values["token_valid"] = false
	}
	if err := model.Update(ctx, &ch, values); err != nil {
		return events.SubSyncDone{}, false, err
	}

	var processed, changed int
	if syncRunID > 0 {
		run, err := FinishSyncRun(ctx, syncRunID, models.SyncStatusFailed, syncErr)
		if err != nil {
			return events.SubSyncDone{}, false, err
		}
		processed, changed = run.ItemsProcessed, run.ItemsChanged
	}

	channelSqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		return events.SubSyncDone{}, false, err
	}

	return events.SubSyncDone{
		ChannelSqid:    channelSqid,
		Status:         string(models.SyncStatusFailed),
		ItemsProcessed: processed,
		ItemsChanged:   changed,
		TokenValid:     ch.TokenValid,
		Error:          errText,
		FinishedAt:     now,
	}, true, nil
}

// SyncUserSubscriptions re-checks a subscriber's Twitch subscription using
// their DB-stored token across all entries (or one channel when channelID > 0)
// and marks any channel whose entry changed dirty.
func SyncUserSubscriptions(ctx context.Context, userID, channelID int64) (SyncUserResult, error) {
	user, err := model.Find[models.TwitchUser](ctx, userID)
	if err != nil {
		return SyncUserResult{}, err
	}

	q := model.Query[models.ListEntry]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		With("channel", "channel.owner")
	if channelID > 0 {
		q = q.WhereEq("channel_id", channelID)
	}

	entries, err := q.Get(ctx)
	if err != nil {
		return SyncUserResult{}, err
	}

	svc := services.From(ctx)
	now := date.Now(ctx).UTC()
	var res SyncUserResult
	dirtySet := make(map[int64]struct{})

	for i := range entries {
		entry := &entries[i]
		if entry.Channel == nil {
			continue
		}

		subbed, err := svc.Twitch.IsUserSubscribed(ctx, &user, entry.Channel)
		if err != nil {
			return res, err
		}

		changed, err := applySubscriptionState(ctx, entry, subbed, now)
		if err != nil {
			return res, err
		}
		res.Checked++
		if changed {
			res.Changed++
			dirtySet[entry.Channel.ID] = struct{}{}
		}
	}

	if len(dirtySet) > 0 {
		ids := slices.Sorted(maps.Keys(dirtySet))
		if err := markChannelsDirty(ctx, ids); err != nil {
			return res, err
		}
		res.AffectedChannel = ids
	}

	return res, nil
}

// syncChannelBatch checks one Helix batch of subscriber UIDs and applies the
// resulting subscription state changes to each entry in batch.
func syncChannelBatch(ctx context.Context, ch *models.Channel, batch []models.ListEntry, now time.Time) (processed, changed int, err error) {
	userIDs := make([]string, 0, len(batch))
	for _, entry := range batch {
		if entry.User != nil && entry.User.UID != "" {
			userIDs = append(userIDs, entry.User.UID)
		}
	}

	var subs map[string]bool
	if len(userIDs) > 0 {
		subs, err = services.From(ctx).Twitch.CheckChannelSubscriptions(ctx, ch, userIDs)
		if err != nil {
			return 0, 0, err
		}
	}

	for i := range batch {
		entry := &batch[i]
		if entry.User == nil {
			continue
		}

		// The channel owner is always valid on their own list.
		subbed := subs[entry.User.UID]
		if ch.OwnerUserID != nil && entry.UserID != nil && *entry.UserID == *ch.OwnerUserID {
			subbed = true
		}

		entryChanged, err := applySubscriptionState(ctx, entry, subbed, now)
		if err != nil {
			return processed, changed, err
		}
		processed++
		if entryChanged {
			changed++
		}
	}

	return processed, changed, nil
}

// applySubscriptionState updates valid/invalidated_at while preserving an
// already-recorded invalidated_at timestamp so the Prime grace window never resets.
func applySubscriptionState(ctx context.Context, entry *models.ListEntry, subbed bool, now time.Time) (bool, error) {
	if subbed {
		if entry.Valid && entry.InvalidatedAt == nil {
			return false, nil
		}
		return true, model.Update(ctx, entry, db.Values{
			"valid":          true,
			"invalidated_at": nil,
		})
	}

	if entry.Valid {
		return true, model.Update(ctx, entry, db.Values{
			"valid":          false,
			"invalidated_at": now,
		})
	}

	if entry.InvalidatedAt == nil {
		return false, model.Update(ctx, entry, db.Values{
			"invalidated_at": now,
		})
	}

	return false, nil
}

// markChannelsDirty flags the given channels so the next public list request
// bumps their cache version and recomputes fresh payloads.
func markChannelsDirty(ctx context.Context, channelIDs []int64) error {
	if len(channelIDs) == 0 {
		return nil
	}
	_, err := db.Table("channels").
		WhereIn("id", channelIDs).
		Update(ctx, db.Values{"list_dirty": true})
	return err
}
