package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTwitchUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "twitch_users", func(table *schema.Blueprint) {
		table.ID()
		table.String("uid").Unique()
		table.String("name").Index()
		table.String("display_name")
		table.Text("avatar_url").Nullable()
		table.String("broadcaster_type").Length(64).Default("")
		table.String("role").Length(32).Default("user")
		table.JSONB("scopes").Default("[]")
		table.Text("access_token").Nullable()
		table.Text("refresh_token").Nullable()
		table.RememberToken()
		table.TimestampsTZ()
	})
}
