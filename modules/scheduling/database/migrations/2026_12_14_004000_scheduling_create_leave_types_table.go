package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeaveTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Boolean("is_paid").Default(false)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
