package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createStudentReceiptsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "student_receipts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("payment_id").References("student_payments", "id").CascadeOnDelete()
		table.String("number").Length(50).Nullable()
		table.Date("issued_on")
		table.Timestamps()

		table.Unique("payment_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX student_receipts_number_unique ON student_receipts (school_id, number) WHERE number IS NOT NULL`)

	return err
}
