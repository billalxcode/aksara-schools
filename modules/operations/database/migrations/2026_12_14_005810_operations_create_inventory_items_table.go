package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("category_id").Nullable()
		table.Foreign("category_id").References("inventory_categories", "id").NullOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(150)
		table.String("unit").Default("pcs")
		table.Integer("quantity").Default(0)
		table.Integer("minimum_quantity").Default(0)
		table.Enum("condition", "good", "fair", "damaged", "retired").Default("good")
		table.String("location").Length(150).Nullable()
		table.Timestamps()

		table.Unique("school_id", "code")
		table.Index("school_id", "category_id")
	})
}
