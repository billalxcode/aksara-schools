package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomFieldValuesTable(ctx context.Context) error {
	return schema.Create(ctx, "custom_field_values", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("definition_id").References("custom_field_definitions", "id").CascadeOnDelete()
		table.String("entity_type").Length(100)
		table.String("entity_id").Length(100)
		table.Text("value_text").Nullable()
		table.Decimal("value_number", 15, 2).Nullable()
		table.Timestamp("value_date").Nullable()
		table.JSONB("value_json").Nullable()
		table.Timestamps()

		table.Unique("definition_id", "entity_id")
		table.Index("school_id", "entity_type", "entity_id")
	})
}
