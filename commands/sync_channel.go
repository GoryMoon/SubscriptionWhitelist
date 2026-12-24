package commands

import (
	"context"
	"flag"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/actions"
	"app/jobs"
	"app/services"
)

// SyncChannel implements the sync:channel CLI command. It resolves a channel
// by Sqid, legacy Hashid, numeric ID, or owner Twitch login/UID and queues
// jobs.SyncChannel (or runs it inline with --sync).
type SyncChannel struct {
	sync bool
}

func (*SyncChannel) Name() string { return "sync:channel" }
func (*SyncChannel) Description() string {
	return "Sync Twitch subscriptions for a channel"
}

func (*SyncChannel) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "channel", Description: "Channel Sqid, legacy Hashid, numeric ID, or owner Twitch login/UID", Required: true},
	}
}

func (cmd *SyncChannel) Flags(flags *flag.FlagSet) {
	registerSyncFlag(flags, &cmd.sync)
}

func (cmd *SyncChannel) Run(ctx context.Context, c *console.Console) error {
	ch, err := actions.ResolveChannelIdentifier(ctx, c.Args[0])
	if err != nil {
		return fmt.Errorf("channel %q not found: %w", c.Args[0], err)
	}

	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		return err
	}

	return dispatchSyncJob(
		ctx,
		c,
		cmd.sync,
		jobs.SyncChannel{ChannelID: ch.ID},
		fmt.Sprintf("Synced channel %s (id=%d).", sqid, ch.ID),
		fmt.Sprintf("Queued subscription sync for channel %s (id=%d).", sqid, ch.ID),
	)
}
