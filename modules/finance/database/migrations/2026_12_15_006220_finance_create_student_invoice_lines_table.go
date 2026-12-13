package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudentInvoiceLinesTable(ctx context.Context) error {
	return schema.Create(ctx, "student_invoice_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("invoice_id").References("student_invoices", "id").CascadeOnDelete()
		table.BigInteger("fee_type_id").Nullable()
		table.Foreign("fee_type_id").References("student_fee_types", "id").NullOnDelete()
		table.String("description").Length(150)
		table.Decimal("amount", 12, 2)
		table.Timestamps()

		table.Index("invoice_id")
	})
}
