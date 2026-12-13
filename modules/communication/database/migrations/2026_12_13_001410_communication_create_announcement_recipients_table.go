package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAnnouncementRecipientsTable(ctx context.Context) error {
	return schema.Create(ctx, "announcement_recipients", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("announcement_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("read_at").Nullable()
		table.Timestamps()

		table.Unique("announcement_id", "user_id")
		table.Index("user_id")
	})
}
