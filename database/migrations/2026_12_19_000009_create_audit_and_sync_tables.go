package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditAndSyncTables(ctx context.Context) error {
	err := schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("channel_id").Constrained().CascadeOnDelete()
		table.ForeignID("actor_user_id").Nullable().References("twitch_users").NullOnDelete()
		table.String("category").Length(32)
		table.String("action").Length(64)
		table.String("target").Nullable()
		table.JSONB("metadata").Default("{}")
		table.TimestampTZ("created_at").UseCurrent()

		table.Index("channel_id", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "sync_runs", func(table *schema.Blueprint) {
		table.ID()
		table.String("job_type").Length(64)
		table.ForeignID("channel_id").Nullable().Constrained().CascadeOnDelete()
		table.String("status").Length(32)
		table.Integer("items_processed").Default(0)
		table.Integer("items_changed").Default(0)
		table.Text("error").Nullable()
		table.TimestampTZ("started_at")
		table.TimestampTZ("finished_at").Nullable()

		table.Index("channel_id", "started_at")
		table.Index("status", "started_at")
	})
}
