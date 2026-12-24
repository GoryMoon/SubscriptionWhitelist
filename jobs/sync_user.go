package jobs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/queue"

	"app/actions"
)

// SyncUser re-checks a subscriber's Twitch subscription status using their
// DB-stored token across all of their list entries (or a single channel when
// ChannelID > 0), marking any channel whose entry changed dirty.
type SyncUser struct {
	UserID    int64
	ChannelID int64 // 0 checks all channels the user has entries on
}

func (SyncUser) JobName() string {
	return "sublist.sync_user"
}

func (SyncUser) JobOptions() queue.Options {
	return queue.Options{
		Queue:   QueueDefault,
		Tries:   3,
		Backoff: []time.Duration{15 * time.Second, time.Minute},
		Timeout: 2 * time.Minute,
	}
}

func (j SyncUser) Handle(ctx context.Context) error {
	_, err := actions.SyncUserSubscriptions(ctx, j.UserID, j.ChannelID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	return err
}
