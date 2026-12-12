package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolModulesTable(ctx context.Context) error {
	return schema.Create(ctx, "school_modules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("module_key").Length(40)
		table.Enum("status", "enabled", "disabled").Default("disabled")
		table.String("reason").Length(255).Nullable()
		table.Timestamps()

		table.Unique("school_id", "module_key")
	})
}
