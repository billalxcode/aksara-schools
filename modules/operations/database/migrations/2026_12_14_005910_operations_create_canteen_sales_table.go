package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCanteenSalesTable(ctx context.Context) error {
	return schema.Create(ctx, "canteen_sales", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").References("canteen_products", "id").RestrictOnDelete()
		table.BigInteger("student_id").Nullable()
		table.Foreign("student_id").References("students", "id").NullOnDelete()
		table.Integer("quantity")
		table.Decimal("unit_price", 12, 2)
		table.Decimal("total", 12, 2)
		table.Enum("payment_method", "cash", "qris", "ewallet", "card", "bank_transfer", "balance")
		table.Timestamp("sold_at")
		table.BigInteger("recorded_by").Nullable()
		table.Foreign("recorded_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "sold_at")
		table.Index("product_id")
		table.Index("student_id")
	})
}
