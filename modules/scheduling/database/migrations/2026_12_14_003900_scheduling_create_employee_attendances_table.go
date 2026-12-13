package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createEmployeeAttendancesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "employee_attendances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("teacher_id").Nullable()
		table.Foreign("teacher_id").References("teachers", "id").CascadeOnDelete()
		table.BigInteger("staff_id").Nullable()
		table.Foreign("staff_id").References("staff", "id").CascadeOnDelete()
		table.Date("date")
		table.Enum("status", "present", "absent", "late", "excused", "sick", "permission", "early_leave")
		table.Timestamp("check_in_at").Nullable()
		table.Timestamp("check_out_at").Nullable()
		table.String("note").Length(255).Nullable()
		table.BigInteger("recorded_by").Nullable()
		table.Foreign("recorded_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "date")
		table.Check("employee_attendances_employee_check", "(teacher_id IS NOT NULL AND staff_id IS NULL) OR (teacher_id IS NULL AND staff_id IS NOT NULL)")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX employee_attendances_teacher_unique ON employee_attendances (teacher_id, date) WHERE teacher_id IS NOT NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX employee_attendances_staff_unique ON employee_attendances (staff_id, date) WHERE staff_id IS NOT NULL`)

	return err
}
