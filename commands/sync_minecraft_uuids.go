package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/actions"
	"app/jobs"
	"app/services"
)

// SyncMinecraftUuids implements the sync:mc-uuids CLI command. When a channel
// argument is supplied it refreshes only that channel's distinct linked
// minecraft_id values; when omitted it refreshes all minecraft_users rows.
// Pass --sync to run inline instead of queueing.
type SyncMinecraftUuids struct {
	sync bool
}

func (*SyncMinecraftUuids) Name() string { return "sync:mc-uuids" }
func (*SyncMinecraftUuids) Description() string {
	return "Refresh Minecraft usernames from Mojang sessionserver for all UUIDs or a single channel"
}

func (*SyncMinecraftUuids) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "channel", Description: "Optional channel Sqid, legacy Hashid, numeric ID, or owner Twitch login/UID", Required: false},
	}
}

func (cmd *SyncMinecraftUuids) Flags(flags *flag.FlagSet) {
	registerSyncFlag(flags, &cmd.sync)
}

func (cmd *SyncMinecraftUuids) Run(ctx context.Context, c *console.Console) error {
	var mcUserIDs []int64
	scope := "all Minecraft UUIDs"

	if len(c.Args) > 0 && strings.TrimSpace(c.Args[0]) != "" {
		ch, err := actions.ResolveChannelIdentifier(ctx, c.Args[0])
		if err != nil {
			return fmt.Errorf("channel %q not found: %w", c.Args[0], err)
		}

		mcUserIDs, err = db.Table("list_entries").
			Distinct().
			WhereEq("channel_id", ch.ID).
			WhereNotNull("minecraft_id").
			OrderBy("minecraft_id").
			Pluck[int64](ctx, "minecraft_id")
		if err != nil {
			return err
		}

		sqid, err := services.From(ctx).IDs.EncodeChannel(ch.ID)
		if err != nil {
			return err
		}
		if len(mcUserIDs) == 0 {
			c.Infof("No linked Minecraft UUIDs for channel %s (id=%d).", sqid, ch.ID)
			return nil
		}
		scope = fmt.Sprintf("%d Minecraft UUID(s) for channel %s (id=%d)", len(mcUserIDs), sqid, ch.ID)
	}

	return dispatchSyncJob(
		ctx,
		c,
		cmd.sync,
		jobs.SyncMinecraftUuids{MinecraftUserIDs: mcUserIDs},
		fmt.Sprintf("Refreshed %s.", scope),
		fmt.Sprintf("Queued UUID refresh for %s.", scope),
	)
}
