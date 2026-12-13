package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomFieldDefinitionsTable(ctx context.Context) error {
	return schema.Create(ctx, "custom_field_definitions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("entity_type").Length(100)
		table.String("key").Length(60)
		table.String("label").Length(150)
		table.Enum("field_type", "text", "long_text", "number", "boolean", "date", "select", "multi_select")
		table.Boolean("is_required").Default(false)
		table.JSONB("options").Nullable()
		table.Timestamps()

		table.Unique("school_id", "entity_type", "key")
	})
}
