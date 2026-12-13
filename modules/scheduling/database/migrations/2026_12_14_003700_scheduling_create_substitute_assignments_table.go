package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubstituteAssignmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "substitute_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("schedule_id").Constrained().CascadeOnDelete()
		table.ForeignID("original_teacher_id").References("teachers", "id").CascadeOnDelete()
		table.ForeignID("substitute_teacher_id").References("teachers", "id").CascadeOnDelete()
		table.Date("date")
		table.String("reason").Length(255)
		table.Enum("status", "assigned", "completed", "cancelled").Default("assigned")
		table.Timestamps()

		table.Unique("schedule_id", "date")
		table.Index("substitute_teacher_id", "date")
		table.Index("school_id", "date")
	})
}
