package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMinecraftUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "minecraft_users", func(table *schema.Blueprint) {
		table.ID()
		table.String("uuid").Length(36).Unique()
		table.String("username").Index()
		table.TimestampsTZ()
	})
}
