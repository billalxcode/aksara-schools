package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "school_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("group").Length(60)
		table.String("key").Length(80)
		table.JSONB("value")
		table.Boolean("is_locked").Default(false)
		table.Timestamps()

		table.Unique("school_id", "group", "key")
	})
}
