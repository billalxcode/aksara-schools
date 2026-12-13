package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLibraryLoansTable(ctx context.Context) error {
	if err := schema.Create(ctx, "library_loans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("copy_id").References("library_copies", "id").CascadeOnDelete()
		table.BigInteger("student_id").Nullable()
		table.Foreign("student_id").References("students", "id").CascadeOnDelete()
		table.BigInteger("teacher_id").Nullable()
		table.Foreign("teacher_id").References("teachers", "id").CascadeOnDelete()
		table.BigInteger("staff_id").Nullable()
		table.Foreign("staff_id").References("staff", "id").CascadeOnDelete()
		table.Date("borrowed_on")
		table.Date("due_on")
		table.Date("returned_on").Nullable()
		table.Enum("status", "active", "returned", "overdue", "lost").Default("active")
		table.Timestamps()

		table.Check("library_loans_borrower_check",
			"(CASE WHEN student_id IS NOT NULL THEN 1 ELSE 0 END + CASE WHEN teacher_id IS NOT NULL THEN 1 ELSE 0 END + CASE WHEN staff_id IS NOT NULL THEN 1 ELSE 0 END) = 1")
		table.Index("school_id", "student_id")
		table.Index("school_id", "teacher_id")
		table.Index("school_id", "staff_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX library_loans_active_unique ON library_loans (copy_id) WHERE returned_on IS NULL`)

	return err
}
