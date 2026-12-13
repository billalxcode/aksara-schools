package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSecurityEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "security_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("event_type").Length(100)
		table.String("ip_address").Length(45).Nullable()
		table.JSONB("detail").Nullable()
		table.Timestamp("created_at")

		table.Index("school_id", "id")
		table.Index("user_id")
		table.Index("event_type")
		table.Index("created_at")
	})
}
