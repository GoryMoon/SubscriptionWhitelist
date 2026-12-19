package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSteamUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "steam_users", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().References("twitch_users").CascadeOnDelete()
		table.String("steam_id").Length(64).Index()
		table.String("name")
		table.String("profile_url")
		table.TimestampsTZ()
	})
}
