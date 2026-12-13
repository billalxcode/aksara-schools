package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryMovementsTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("item_id").References("inventory_items", "id").CascadeOnDelete()
		table.Enum("type", "in", "out", "adjustment")
		table.Integer("quantity")
		table.String("note").Length(255).Nullable()
		table.BigInteger("recorded_by").Nullable()
		table.Foreign("recorded_by").References("users", "id").NullOnDelete()
		table.Timestamp("occurred_at")
		table.Timestamps()

		table.Index("item_id", "occurred_at")
	})
}
