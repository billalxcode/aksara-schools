package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPayrollItemsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "payroll_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("payroll_run_id").References("payroll_runs", "id").CascadeOnDelete()
		table.BigInteger("teacher_id").Nullable()
		table.Foreign("teacher_id").References("teachers", "id").CascadeOnDelete()
		table.BigInteger("staff_id").Nullable()
		table.Foreign("staff_id").References("staff", "id").CascadeOnDelete()
		table.Decimal("base_salary", 12, 2)
		table.Decimal("allowances", 12, 2).Default(0)
		table.Decimal("deductions", 12, 2).Default(0)
		table.Decimal("net_salary", 12, 2)
		table.String("note").Length(255).Nullable()
		table.Timestamps()

		table.Check("payroll_items_employee_check", "(CASE WHEN teacher_id IS NOT NULL THEN 1 ELSE 0 END + CASE WHEN staff_id IS NOT NULL THEN 1 ELSE 0 END) = 1")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX payroll_items_teacher_unique ON payroll_items (payroll_run_id, teacher_id) WHERE teacher_id IS NOT NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX payroll_items_staff_unique ON payroll_items (payroll_run_id, staff_id) WHERE staff_id IS NOT NULL`)

	return err
}
