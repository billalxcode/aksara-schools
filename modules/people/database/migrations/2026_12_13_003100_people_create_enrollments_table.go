package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createEnrollmentsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "enrollments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.Enum("type", "new", "returning", "transfer_in", "transfer_out", "re_enrollment", "special")
		table.Enum("status", "enrolled", "transferred_out", "withdrawn", "completed", "cancelled").Default("enrolled")
		table.Date("started_on")
		table.Date("ended_on").Nullable()
		table.Timestamps()

		table.Index("class_id")
		table.Index("school_id", "student_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX enrollments_active_unique ON enrollments (student_id, academic_year_id) WHERE ended_on IS NULL`)

	return err
}
