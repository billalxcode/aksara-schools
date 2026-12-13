package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("sender_id").Nullable().References("users", "id").NullOnDelete()
		table.Text("body")
		table.ForeignID("reply_to_id").Nullable().References("messages", "id").NullOnDelete()
		table.Timestamp("edited_at").Nullable()
		table.Timestamps()

		table.Index("conversation_id", "id")
		table.Index("sender_id")
		table.Index("reply_to_id")
	})
}
