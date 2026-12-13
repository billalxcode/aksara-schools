package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchedulesTable(ctx context.Context) error {
	return schema.Create(ctx, "schedules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("teacher_id").Constrained().CascadeOnDelete()
		table.ForeignID("period_id").References("timetable_periods", "id").CascadeOnDelete()
		table.Integer("day_of_week")
		table.Timestamps()

		table.Unique("class_id", "day_of_week", "period_id")
		table.Unique("teacher_id", "day_of_week", "period_id")
		table.Index("school_id", "class_id")
		table.Index("school_id", "teacher_id")
		table.Index("period_id")
		table.Check("schedules_day_of_week_check", "day_of_week >= 1 AND day_of_week <= 7")
	})
}
