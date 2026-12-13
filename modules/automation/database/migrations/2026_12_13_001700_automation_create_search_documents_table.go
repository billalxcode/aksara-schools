package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSearchDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "search_documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("entity_type").Length(100)
		table.String("entity_id").Length(100)
		table.String("title").Length(255)
		table.Text("content")
		table.String("required_permission").Length(120).Nullable()
		table.JSONB("metadata").Nullable()
		table.Timestamps()

		table.Unique("school_id", "entity_type", "entity_id")
		table.Index("school_id")
		table.FullText("title", "content")
	})
}
