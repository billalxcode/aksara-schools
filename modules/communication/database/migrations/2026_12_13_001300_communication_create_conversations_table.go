package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConversationsTable(ctx context.Context) error {
	return schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.Enum("type", "direct", "group")
		table.String("title").Length(100).Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamp("last_message_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "id")
		table.Index("last_message_at")
	})
}
