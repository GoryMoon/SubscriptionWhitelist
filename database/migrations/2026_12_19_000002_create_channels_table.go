package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChannelsTable(ctx context.Context) error {
	return schema.Create(ctx, "channels", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_user_id").Nullable().Unique().References("twitch_users").CascadeOnDelete()
		table.String("legacy_hashid").Length(64).Nullable().Unique()
		table.Boolean("enabled").Default(false)
		table.JSONB("valid_plans").Nullable()
		table.Boolean("auto_sync").Default(false)
		table.String("sync_option").Length(32).Default("weekly")
		table.Integer("grace_period_hours").Default(0)
		table.Boolean("list_dirty").Default(true)
		table.BigInteger("requests").Default(0)
		table.Boolean("token_valid").Default(true)
		table.TimestampTZ("last_synced_at").Nullable()
		table.Text("last_sync_error").Nullable()
		table.TimestampsTZ()

		table.Index("enabled", "auto_sync", "sync_option")
	})
}
