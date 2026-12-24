package actions

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/integrations/mojang"
	"app/models"
	"app/services"
)

var (
	// SyncMinecraftUUIDMaxRequestsPerRun caps Mojang sessionserver calls per job
	// invocation before requeueing remaining IDs. Overridden only in tests.
	SyncMinecraftUUIDMaxRequestsPerRun = 550
	// SyncMinecraftUUIDContinuationDelay is the cooldown before retrying after
	// hitting SyncMinecraftUUIDMaxRequestsPerRun or Mojang HTTP 429.
	SyncMinecraftUUIDContinuationDelay = 11 * time.Minute
)

// SyncMinecraftEntryResult describes the outcome of looking up a single list
// entry's Minecraft username.
type SyncMinecraftEntryResult struct {
	UserID      *int64
	UserSqid    string
	EntrySqid   string
	ChannelSqid string
	Username    string
	UUID        string
	Verified    bool
}

// SyncMinecraftBatchResult reports how many entries SyncChannelMinecraftNames
// submitted to Mojang and how many links changed.
type SyncMinecraftBatchResult struct {
	ChannelSqid string
	Processed   int
	Changed     int
	FinishedAt  time.Time
}

// SyncMinecraftUUIDResult summarizes one chunk of SyncMinecraftUUIDChunk,
// including per-channel changed counts and any unprocessed minecraft_users IDs.
type SyncMinecraftUUIDResult struct {
	Processed              int
	Changed                int
	TotalProcessed         int
	TotalChanged           int
	AffectedChannelIDs     []int64
	AffectedChannelChanges map[int64]int
	RemainingIDs           []int64
	Completed              bool
	FinishedAt             time.Time
}

// SyncMinecraftEntry looks up a single entry's Minecraft username via Mojang,
// upserting into minecraft_users on match or unlinking and orphan-cleaning on
// 404. Mojang 429 (ErrRateLimited) is returned directly so the job releases.
func SyncMinecraftEntry(ctx context.Context, entryID int64) (SyncMinecraftEntryResult, error) {
	entry, err := model.Find[models.ListEntry](ctx, entryID)
	if err != nil {
		return SyncMinecraftEntryResult{}, err
	}

	// Keep profileErr distinct from err so Sqid encoding cannot shadow 404.
	svc := services.From(ctx)
	profile, profileErr := svc.Mojang.ProfileByUsername(ctx, entry.Username)
	if errors.Is(profileErr, mojang.ErrRateLimited) {
		return SyncMinecraftEntryResult{}, profileErr
	}

	entrySqid, err := svc.IDs.EncodeEntry(entry.ID)
	if err != nil {
		return SyncMinecraftEntryResult{}, err
	}
	channelSqid, err := svc.IDs.EncodeChannel(entry.ChannelID)
	if err != nil {
		return SyncMinecraftEntryResult{}, err
	}

	res := SyncMinecraftEntryResult{
		UserID:      entry.UserID,
		EntrySqid:   entrySqid,
		ChannelSqid: channelSqid,
	}
	if entry.UserID != nil {
		userSqid, err := svc.IDs.EncodeUser(*entry.UserID)
		if err != nil {
			return SyncMinecraftEntryResult{}, err
		}
		res.UserSqid = userSqid
	}

	prevID := entry.MinecraftID

	switch {
	case errors.Is(profileErr, mojang.ErrNotFound):
		if prevID != nil {
			if err := model.Update(ctx, &entry, db.Values{"minecraft_id": nil}); err != nil {
				return SyncMinecraftEntryResult{}, err
			}
			if err := deleteOrphanMinecraftUser(ctx, prevID); err != nil {
				return SyncMinecraftEntryResult{}, err
			}
			if err := markChannelsDirty(ctx, []int64{entry.ChannelID}); err != nil {
				return SyncMinecraftEntryResult{}, err
			}
		}
		return res, nil

	case profileErr != nil:
		return SyncMinecraftEntryResult{}, profileErr
	}

	mc, changed, err := linkMinecraftProfile(ctx, &entry, profile.ID, profile.Name)
	if err != nil {
		return SyncMinecraftEntryResult{}, err
	}
	if changed {
		if err := markChannelsDirty(ctx, []int64{entry.ChannelID}); err != nil {
			return SyncMinecraftEntryResult{}, err
		}
	}

	res.Username = mc.Username
	res.UUID = mc.UUID
	res.Verified = true
	return res, nil
}

// SyncChannelMinecraftNames batch-resolves Minecraft profiles (10 names per
// Mojang POST via Mojang.ProfilesByUsernames) for entryIDs, or all unlinked
// entries on channelID when entryIDs is empty. Marks the channel dirty when any
// entry changes and updates syncRunID when provided.
func SyncChannelMinecraftNames(ctx context.Context, channelID int64, entryIDs []int64, syncRunID int64) (SyncMinecraftBatchResult, error) {
	svc := services.From(ctx)
	channelSqid, err := svc.IDs.EncodeChannel(channelID)
	if err != nil {
		return SyncMinecraftBatchResult{}, err
	}

	q := model.Query[models.ListEntry]().
		WhereEq("channel_id", channelID).
		OrderBy("id")
	if len(entryIDs) > 0 {
		q = q.WhereIn("id", entryIDs)
	} else {
		q = q.WhereNull("minecraft_id")
	}

	entries, err := q.Get(ctx)
	if err != nil {
		return SyncMinecraftBatchResult{}, err
	}

	if len(entries) == 0 {
		now := date.Now(ctx).UTC()
		if syncRunID > 0 {
			if _, err := FinishSyncRun(ctx, syncRunID, models.SyncStatusSucceeded, nil); err != nil {
				return SyncMinecraftBatchResult{}, err
			}
		}
		return SyncMinecraftBatchResult{
			ChannelSqid: channelSqid,
			FinishedAt:  now,
		}, nil
	}

	usernames := make([]string, 0, len(entries))
	for _, entry := range entries {
		usernames = append(usernames, entry.Username)
	}

	profiles, err := svc.Mojang.ProfilesByUsernames(ctx, usernames)
	if err != nil {
		return SyncMinecraftBatchResult{}, err
	}

	byLowerName := make(map[string]mojang.Profile, len(profiles))
	for _, p := range profiles {
		byLowerName[strings.ToLower(p.Name)] = p
	}

	changed := 0
	for i := range entries {
		entry := &entries[i]
		p, ok := byLowerName[strings.ToLower(entry.Username)]
		if !ok {
			continue
		}

		_, entryChanged, err := linkMinecraftProfile(ctx, entry, p.ID, p.Name)
		if err != nil {
			return SyncMinecraftBatchResult{}, err
		}
		if entryChanged {
			changed++
		}
	}

	if changed > 0 {
		if err := markChannelsDirty(ctx, []int64{channelID}); err != nil {
			return SyncMinecraftBatchResult{}, err
		}
	}

	now := date.Now(ctx).UTC()
	if syncRunID > 0 {
		if _, err := AddSyncRunProgress(ctx, syncRunID, len(entries), changed); err != nil {
			return SyncMinecraftBatchResult{}, err
		}
		if _, err := FinishSyncRun(ctx, syncRunID, models.SyncStatusSucceeded, nil); err != nil {
			return SyncMinecraftBatchResult{}, err
		}
	}

	return SyncMinecraftBatchResult{
		ChannelSqid: channelSqid,
		Processed:   len(entries),
		Changed:     changed,
		FinishedAt:  now,
	}, nil
}

// SyncMinecraftUUIDChunk refreshes usernames from Mojang's sessionserver for up
// to SyncMinecraftUUIDMaxRequestsPerRun rows in minecraft_users. On the cap or
// HTTP 429, remaining IDs are returned for delayed continuation. Every channel
// referencing a renamed UUID is marked dirty (fixing v1 bug #6).
func SyncMinecraftUUIDChunk(ctx context.Context, mcUserIDs []int64, syncRunID int64) (SyncMinecraftUUIDResult, error) {
	// Treat empty mcUserIDs as "all" because encoding/json/v2 round-trips nil
	// slices as [] across queues.
	ids := mcUserIDs
	if len(ids) == 0 {
		var err error
		ids, err = db.Table("minecraft_users").OrderBy("id").Pluck[int64](ctx, "id")
		if err != nil {
			return SyncMinecraftUUIDResult{}, err
		}
	}

	if len(ids) == 0 {
		now := date.Now(ctx).UTC()
		var totalProcessed, totalChanged int
		if syncRunID > 0 {
			run, err := FinishSyncRun(ctx, syncRunID, models.SyncStatusSucceeded, nil)
			if err != nil {
				return SyncMinecraftUUIDResult{}, err
			}
			totalProcessed, totalChanged = run.ItemsProcessed, run.ItemsChanged
		}
		return SyncMinecraftUUIDResult{
			TotalProcessed: totalProcessed,
			TotalChanged:   totalChanged,
			Completed:      true,
			FinishedAt:     now,
		}, nil
	}

	users, err := model.Query[models.MinecraftUser]().
		WhereIn("id", ids).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return SyncMinecraftUUIDResult{}, err
	}

	svc := services.From(ctx)
	maxRequests := max(1, SyncMinecraftUUIDMaxRequestsPerRun)
	requests := 0
	processed := 0
	changed := 0
	affectedChanges := make(map[int64]int)
	var remaining []int64

	for i := range users {
		mcUser := &users[i]
		if requests >= maxRequests {
			remaining = collectMCUserIDs(users[i:])
			break
		}

		profile, err := svc.Mojang.ProfileByUUID(ctx, mcUser.UUID)
		if errors.Is(err, mojang.ErrRateLimited) {
			// Include the rate-limited ID so the continuation retries it.
			remaining = collectMCUserIDs(users[i:])
			break
		}
		if errors.Is(err, mojang.ErrNotFound) {
			slog.WarnContext(ctx, "mojang uuid profile not found during sync", "minecraft_user_id", mcUser.ID, "uuid", mcUser.UUID)
			requests++
			processed++
			continue
		}
		if err != nil {
			// Flush committed renames and changed count before retrying; skip
			// processed so attempt #2 doesn't double-count items_processed.
			if len(affectedChanges) > 0 {
				_ = markChannelsDirty(ctx, slices.Sorted(maps.Keys(affectedChanges)))
			}
			if syncRunID > 0 && changed > 0 {
				_, _ = AddSyncRunProgress(ctx, syncRunID, 0, changed)
			}
			return SyncMinecraftUUIDResult{}, err
		}

		requests++
		processed++

		if profile.Name != mcUser.Username {
			if err := model.Update(ctx, mcUser, db.Values{"username": profile.Name}); err != nil {
				return SyncMinecraftUUIDResult{}, err
			}
			changed++

			// Invalidate every channel referencing this shared UUID (v1 only dirtied one).
			channelIDs, err := db.Table("list_entries").
				Distinct().
				WhereEq("minecraft_id", mcUser.ID).
				Pluck[int64](ctx, "channel_id")
			if err != nil {
				return SyncMinecraftUUIDResult{}, err
			}
			for _, cid := range channelIDs {
				affectedChanges[cid]++
			}
		}
	}

	affectedIDs := slices.Sorted(maps.Keys(affectedChanges))
	if len(affectedIDs) > 0 {
		if err := markChannelsDirty(ctx, affectedIDs); err != nil {
			return SyncMinecraftUUIDResult{}, err
		}
	}

	totalProcessed, totalChanged := processed, changed
	completed := len(remaining) == 0
	if syncRunID > 0 {
		run, err := AddSyncRunProgress(ctx, syncRunID, processed, changed)
		if err != nil {
			return SyncMinecraftUUIDResult{}, err
		}
		totalProcessed, totalChanged = run.ItemsProcessed, run.ItemsChanged
		if completed {
			run, err = FinishSyncRun(ctx, syncRunID, models.SyncStatusSucceeded, nil)
			if err != nil {
				return SyncMinecraftUUIDResult{}, err
			}
			totalProcessed, totalChanged = run.ItemsProcessed, run.ItemsChanged
		}
	}

	return SyncMinecraftUUIDResult{
		Processed:              processed,
		Changed:                changed,
		TotalProcessed:         totalProcessed,
		TotalChanged:           totalChanged,
		AffectedChannelIDs:     affectedIDs,
		AffectedChannelChanges: affectedChanges,
		RemainingIDs:           remaining,
		Completed:              completed,
		FinishedAt:             date.Now(ctx).UTC(),
	}, nil
}

// linkMinecraftProfile upserts the canonical minecraft_users row (reusing it
// when unchanged to skip redundant queries), links entry to it, removes any
// replaced orphan row, and reports whether the link or stored username changed.
func linkMinecraftProfile(ctx context.Context, entry *models.ListEntry, rawUUID, username string) (*models.MinecraftUser, bool, error) {
	normalized := mojang.NormalizeUUID(rawUUID)
	var mc *models.MinecraftUser
	nameChanged := true

	existing, err := model.Query[models.MinecraftUser]().
		WhereEq("uuid", normalized).
		First(ctx)
	if err == nil {
		nameChanged = existing.Username != username
		if !nameChanged {
			mc = &existing
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}

	if mc == nil {
		mc, err = upsertMinecraftUser(ctx, normalized, username)
		if err != nil {
			return nil, false, err
		}
	}

	prevID := entry.MinecraftID
	linkChanged := prevID == nil || *prevID != mc.ID
	if linkChanged {
		if err := model.Update(ctx, entry, db.Values{"minecraft_id": mc.ID}); err != nil {
			return nil, false, err
		}
		if prevID != nil {
			if err := deleteOrphanMinecraftUser(ctx, prevID); err != nil {
				return nil, false, err
			}
		}
	}

	return mc, linkChanged || nameChanged, nil
}

// upsertMinecraftUser normalizes rawUUID to hyphenated 36-char form, upserts
// into the shared minecraft_users table, and returns the canonical row.
func upsertMinecraftUser(ctx context.Context, rawUUID, username string) (*models.MinecraftUser, error) {
	normalized := mojang.NormalizeUUID(rawUUID)
	now := date.Now(ctx).UTC()

	_, err := db.Table("minecraft_users").UpsertSet(ctx,
		[]db.Values{{
			"uuid":       normalized,
			"username":   username,
			"created_at": now,
			"updated_at": now,
		}},
		[]string{"uuid"},
		db.Values{
			"username":   db.Excluded("username"),
			"updated_at": db.Excluded("updated_at"),
		},
	)
	if err != nil {
		return nil, err
	}

	mc, err := model.Query[models.MinecraftUser]().
		WhereEq("uuid", normalized).
		First(ctx)
	if err != nil {
		return nil, err
	}

	return &mc, nil
}

// deleteOrphanMinecraftUser removes a minecraft_users row only when no
// list_entries remain linked to it, preserving shared UNIQUE(uuid) records
// across channels.
func deleteOrphanMinecraftUser(ctx context.Context, minecraftID *int64) error {
	if minecraftID == nil || *minecraftID == 0 {
		return nil
	}

	refs, err := model.Query[models.ListEntry]().
		WhereEq("minecraft_id", *minecraftID).
		Count(ctx)
	if err != nil {
		return err
	}
	if refs > 0 {
		return nil
	}

	_, err = db.Table("minecraft_users").
		WhereEq("id", *minecraftID).
		Delete(ctx)
	return err
}

// collectMCUserIDs extracts IDs from a slice of MinecraftUser models for
// continuation payloads.
func collectMCUserIDs(users []models.MinecraftUser) []int64 {
	out := make([]int64, len(users))
	for i, u := range users {
		out[i] = u.ID
	}
	return out
}
