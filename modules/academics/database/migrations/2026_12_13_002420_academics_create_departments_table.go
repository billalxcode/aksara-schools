package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDepartmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "departments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.BigInteger("parent_id").Nullable()
		table.Foreign("parent_id").References("departments", "id").NullOnDelete()
		table.Timestamps()

		table.Unique("school_id", "name")
		table.Index("parent_id")
	})
}
