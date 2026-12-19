package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPatreonUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "patreon_users", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().References("twitch_users").CascadeOnDelete()
		table.String("patreon_id").Length(64).Index()
		table.String("vanity").Nullable()
		table.String("url").Nullable()
		table.String("campaign_id").Length(64).Nullable()
		table.Boolean("token_valid").Default(true)
		table.Text("access_token").Nullable()
		table.Text("refresh_token").Nullable()
		table.TimestampsTZ()
	})
}
