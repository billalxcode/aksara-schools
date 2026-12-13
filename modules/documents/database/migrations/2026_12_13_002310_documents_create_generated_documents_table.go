package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGeneratedDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "generated_documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("template_id").Nullable()
		table.Foreign("template_id").References("document_templates", "id").NullOnDelete()
		table.String("template_key").Length(60)
		table.Integer("template_version")
		table.String("entity_type").Length(100).Nullable()
		table.String("entity_id").Length(100).Nullable()
		table.JSONB("data")
		table.Text("rendered_html")
		table.Timestamp("rendered_at")
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "id")
		table.Index("school_id", "entity_type", "entity_id")
	})
}
