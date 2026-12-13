package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTimetablePeriodsTable(ctx context.Context) error {
	return schema.Create(ctx, "timetable_periods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("name").Length(50)
		table.Integer("sequence")
		table.Integer("starts_at_minute")
		table.Integer("ends_at_minute")
		table.Boolean("is_break").Default(false)
		table.Timestamps()

		table.Unique("school_id", "sequence")
		table.Check("timetable_periods_minutes_check", "starts_at_minute >= 0 AND starts_at_minute <= 1439 AND ends_at_minute >= 0 AND ends_at_minute <= 1439 AND ends_at_minute > starts_at_minute")
	})
}
