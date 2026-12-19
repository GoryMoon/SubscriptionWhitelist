package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChannelMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "channel_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("channel_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").References("twitch_users").CascadeOnDelete()
		table.String("role").Length(32)
		table.ForeignID("invited_by").Nullable().References("twitch_users").NullOnDelete()
		table.TimestampsTZ()

		table.Unique("channel_id", "user_id")
		table.Index("user_id")
	})
}
