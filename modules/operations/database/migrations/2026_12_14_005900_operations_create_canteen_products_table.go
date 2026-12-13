package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCanteenProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "canteen_products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Decimal("price", 12, 2)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("school_id", "name")
	})
}
