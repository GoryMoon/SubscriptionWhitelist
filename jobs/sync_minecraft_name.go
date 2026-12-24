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
)

// SyncMinecraftName resolves a single list entry's Minecraft username via
// Mojang, upserting and linking minecraft_users (or unlinking and cleaning up
// orphans on 404). It releases for 1 minute on Mojang 429, marks the channel
// dirty, and broadcasts MCUserSyncDone to the subscriber (when linked) and
// the owning channel.
type SyncMinecraftName struct {
	EntryID int64
}

func (SyncMinecraftName) JobName() string {
	return "sublist.sync_mc_name"
}

func (SyncMinecraftName) JobOptions() queue.Options {
	return queue.Options{
		Queue:     QueueDefault,
		RetryFor:  30 * time.Minute,
		MaxErrors: 3,
		Timeout:   time.Minute,
	}
}

func (j SyncMinecraftName) Handle(ctx context.Context) error {
	res, err := actions.SyncMinecraftEntry(ctx, j.EntryID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Entry was deleted before the worker ran; drop without retrying.
		return queue.Delete()
	case errors.Is(err, mojang.ErrRateLimited):
		// Requeue cleanly on Mojang 429 without counting toward MaxErrors.
		return queue.Release(time.Minute)
	case err != nil:
		return err
	}

	if res.UserSqid == "" && res.ChannelSqid == "" {
		return nil
	}

	return event.Dispatch(ctx, events.MCUserSyncDone{
		UserSqid:    res.UserSqid,
		EntrySqid:   res.EntrySqid,
		ChannelSqid: res.ChannelSqid,
		Username:    res.Username,
		UUID:        res.UUID,
		Verified:    res.Verified,
	})
}
