package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type").Length(100)
		table.String("title").Length(150)
		table.Text("body")
		table.JSONB("data").Nullable()
		table.Timestamp("read_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "user_id", "read_at")
		table.Index("user_id", "id")
	})
}
