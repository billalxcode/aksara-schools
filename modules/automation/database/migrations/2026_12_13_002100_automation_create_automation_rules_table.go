package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAutomationRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "automation_rules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.String("event_type").Length(100)
		table.JSONB("conditions")
		table.JSONB("actions")
		table.Boolean("is_enabled").Default(true)
		table.Timestamps()

		table.Index("school_id", "event_type")
		table.Index("school_id", "is_enabled")
	})
}
