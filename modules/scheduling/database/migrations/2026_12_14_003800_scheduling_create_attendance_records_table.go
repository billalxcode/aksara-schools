package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAttendanceRecordsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "attendance_records", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.Date("date")
		table.BigInteger("period_id").Nullable()
		table.Foreign("period_id").References("timetable_periods", "id").NullOnDelete()
		table.Enum("status", "present", "absent", "late", "excused", "sick", "permission", "early_leave")
		table.String("note").Length(255).Nullable()
		table.BigInteger("recorded_by").Nullable()
		table.Foreign("recorded_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "class_id", "date")
		table.Index("school_id", "student_id", "date")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX attendance_records_daily_unique ON attendance_records (student_id, date) WHERE period_id IS NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX attendance_records_period_unique ON attendance_records (student_id, date, period_id) WHERE period_id IS NOT NULL`)

	return err
}
