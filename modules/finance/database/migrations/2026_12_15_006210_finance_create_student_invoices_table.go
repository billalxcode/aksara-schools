package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createStudentInvoicesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "student_invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.BigInteger("academic_year_id").Nullable()
		table.Foreign("academic_year_id").References("academic_years", "id").NullOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.String("number").Length(50).Nullable()
		table.Date("issued_on")
		table.Date("due_on")
		table.Enum("status", "draft", "issued", "paid", "cancelled").Default("draft")
		table.Decimal("total", 12, 2)
		table.Decimal("paid_amount", 12, 2).Default(0)
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Index("school_id", "student_id")
		table.Index("school_id", "status")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX student_invoices_number_unique ON student_invoices (school_id, number) WHERE number IS NOT NULL`)

	return err
}
