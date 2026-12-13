package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPromotionBatchesTable(ctx context.Context) error {
	return schema.Create(ctx, "promotion_batches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("from_academic_year_id").References("academic_years", "id").CascadeOnDelete()
		table.BigInteger("to_academic_year_id").Nullable()
		table.Foreign("to_academic_year_id").References("academic_years", "id").NullOnDelete()
		table.Enum("status", "draft", "finalized", "archived").Default("draft")
		table.BigInteger("created_by").Nullable()
		table.Foreign("created_by").References("users", "id").NullOnDelete()
		table.Timestamp("finalized_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "from_academic_year_id")
	})
}
