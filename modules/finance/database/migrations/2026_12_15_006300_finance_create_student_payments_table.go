package migrations

import (
	"go.laravel.com/schema"

	"context"
)

func createStudentPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "student_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("invoice_id").References("student_invoices", "id").RestrictOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.Decimal("amount", 12, 2)
		table.Enum("method", "cash", "bank_transfer", "qris", "ewallet", "card")
		table.String("reference").Length(100).Nullable()
		table.Date("paid_on")
		table.String("notes").Length(255).Nullable()
		table.BigInteger("recorded_by").Nullable()
		table.Foreign("recorded_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("invoice_id")
		table.Index("school_id", "student_id")
	})
}
