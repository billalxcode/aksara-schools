package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdmissionPeriodsTable(ctx context.Context) error {
	return schema.Create(ctx, "admission_periods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.ForeignID("grade_level_id").Constrained().RestrictOnDelete()
		table.String("name").Length(100)
		table.Timestamp("opens_at")
		table.Timestamp("closes_at")
		table.Integer("capacity")
		table.Enum("status", "open", "closed", "archived").Default("open")
		table.Timestamps()

		table.Index("school_id", "academic_year_id")
		table.Index("school_id", "status")
	})
}
