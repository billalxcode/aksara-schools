package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createScholarshipProgramsTable(ctx context.Context) error {
	return schema.Create(ctx, "scholarship_programs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Enum("type", "scholarship", "discount", "waiver").Default("scholarship")
		table.Decimal("percentage", 5, 2).Nullable()
		table.Decimal("amount", 12, 2).Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("school_id", "code")
		table.Check("scholarship_programs_value_check", "(percentage IS NOT NULL AND amount IS NULL) OR (percentage IS NULL AND amount IS NOT NULL)")
	})
}
