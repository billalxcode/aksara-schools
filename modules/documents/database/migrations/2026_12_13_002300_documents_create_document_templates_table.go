package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentTemplatesTable(ctx context.Context) error {
	return schema.Create(ctx, "document_templates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("key").Length(60)
		table.String("name").Length(150)
		table.String("type").Length(40).Default("custom")
		table.Text("body")
		table.Integer("version").Default(1)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("school_id", "key")
	})
}
