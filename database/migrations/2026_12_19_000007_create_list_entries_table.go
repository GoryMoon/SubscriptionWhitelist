package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createListEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "list_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("channel_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("twitch_users").CascadeOnDelete()
		table.ForeignID("minecraft_id").Nullable().References("minecraft_users").NullOnDelete()
		table.ForeignID("steam_id").Nullable().References("steam_users").NullOnDelete()
		table.String("username")
		table.Boolean("valid").Default(true)
		table.TimestampTZ("invalidated_at").Nullable()
		table.TimestampsTZ()

		table.Unique("channel_id", "username")
		table.Unique("channel_id", "user_id")
		table.Index("channel_id", "valid", "id")
		table.Index("user_id")
		table.Index("minecraft_id")
	})
}
