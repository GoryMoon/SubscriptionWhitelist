package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

// SyncDispatcher fans out SyncChannel jobs onto QueueSync for every enabled,
// auto-syncing channel matching Option.
type SyncDispatcher struct {
	Option models.SyncOption
}

func (SyncDispatcher) JobName() string {
	return "sublist.sync_dispatcher"
}

func (SyncDispatcher) JobOptions() queue.Options {
	return queue.Options{
		Queue:   QueueSync,
		Tries:   2,
		Timeout: 2 * time.Minute,
	}
}

func (j SyncDispatcher) Handle(ctx context.Context) error {
	channelIDs, err := actions.ChannelIDsForSyncOption(ctx, j.Option)
	if err != nil {
		return err
	}
	if len(channelIDs) == 0 {
		return nil
	}

	batch := make([]SyncChannel, len(channelIDs))
	for i, id := range channelIDs {
		batch[i] = SyncChannel{ChannelID: id}
	}

	_, err = queue.OnQueue(QueueSync).Bulk(ctx, batch)
	return err
}
