package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudentFeeTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "student_fee_types", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Decimal("default_amount", 12, 2)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
