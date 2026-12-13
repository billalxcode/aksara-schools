package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAnnouncementsTable(ctx context.Context) error {
	return schema.Create(ctx, "announcements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("author_id").Nullable().References("users", "id").NullOnDelete()
		table.String("title").Length(150)
		table.Text("body")
		table.Enum("status", "draft", "published", "archived").Default("draft")
		table.Boolean("pinned").Default(false)
		table.Boolean("urgent").Default(false)
		table.Timestamp("published_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "status", "published_at")
		table.Index("school_id", "id")
	})
}
