package commands

import (
	"context"
	"flag"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/actions"
	"app/jobs"
	"app/services"
)

// SyncMinecraftNames implements the sync:mc-names CLI command. It queues
// jobs.SyncAllMinecraftNames for all entries on the resolved channel that have
// no linked minecraft_id (or runs inline with --sync).
type SyncMinecraftNames struct {
	sync bool
}

func (*SyncMinecraftNames) Name() string { return "sync:mc-names" }
func (*SyncMinecraftNames) Description() string {
	return "Look up Minecraft profiles for all unlinked list entries on a channel"
}

func (*SyncMinecraftNames) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "channel", Description: "Channel Sqid, legacy Hashid, numeric ID, or owner Twitch login/UID", Required: true},
	}
}

func (cmd *SyncMinecraftNames) Flags(flags *flag.FlagSet) {
	registerSyncFlag(flags, &cmd.sync)
}

func (cmd *SyncMinecraftNames) Run(ctx context.Context, c *console.Console) error {
	ch, err := actions.ResolveChannelIdentifier(ctx, c.Args[0])
	if err != nil {
		return fmt.Errorf("channel %q not found: %w", c.Args[0], err)
	}

	entryIDs, err := db.Table("list_entries").
		WhereEq("channel_id", ch.ID).
		WhereNull("minecraft_id").
		OrderBy("id").
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
	if err != nil {
		return err
	}
	if len(entryIDs) == 0 {
		c.Infof("No unlinked Minecraft entries for channel %s (id=%d).", sqid, ch.ID)
		return nil
	}

	job := jobs.SyncAllMinecraftNames{
		ChannelID: ch.ID,
		EntryIDs:  entryIDs,
	}

	return dispatchSyncJob(
		ctx,
		c,
		cmd.sync,
		job,
		fmt.Sprintf("Synced %d Minecraft name(s) for channel %s (id=%d).", len(entryIDs), sqid, ch.ID),
		fmt.Sprintf("Queued Minecraft name sync for %d entr(y/ies) on channel %s (id=%d).", len(entryIDs), sqid, ch.ID),
	)
}
