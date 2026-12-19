package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRequestStatsTables(ctx context.Context) error {
	err := schema.Create(ctx, "request_stats", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("channel_id").Constrained().CascadeOnDelete()
		table.String("endpoint").Length(64).Nullable()
		table.Boolean("cache_hit").Default(false)
		table.Text("agent").Nullable()
		table.String("ip").Length(64).Nullable()
		table.TimestampTZ("created_at").UseCurrent()

		table.Index("channel_id", "created_at")
		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "request_stats_hourly", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("channel_id").Constrained().CascadeOnDelete()
		table.TimestampTZ("bucket_hour")
		table.String("endpoint_group").Length(32)
		table.BigInteger("hits").Default(0)
		table.BigInteger("cache_hits").Default(0)
		table.BigInteger("rate_limited").Default(0)

		table.Unique("channel_id", "bucket_hour", "endpoint_group")
		table.Index("bucket_hour")
	})
}
