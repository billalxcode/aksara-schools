package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationDeliveriesTable(ctx context.Context) error {
	return schema.Create(ctx, "notification_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("notification_id").Constrained().CascadeOnDelete()
		table.Enum("channel", "in_app", "email")
		table.Enum("status", "queued", "sent", "failed").Default("queued")
		table.String("error").Length(255).Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()

		table.Unique("notification_id", "channel")
	})
}
