package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExpensesTable(ctx context.Context) error {
	return schema.Create(ctx, "expenses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("vendor_id").Nullable()
		table.Foreign("vendor_id").References("vendors", "id").NullOnDelete()
		table.String("category").Length(60).Nullable()
		table.String("description").Length(255)
		table.Decimal("amount", 12, 2)
		table.Date("expense_date")
		table.Enum("status", "draft", "approved", "paid", "cancelled").Default("draft")
		table.BigInteger("approved_by").Nullable()
		table.Foreign("approved_by").References("users", "id").NullOnDelete()
		table.Timestamp("approved_at").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.BigInteger("created_by").Nullable()
		table.Foreign("created_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "status")
		table.Index("expense_date")
		table.Index("vendor_id")
	})
}
