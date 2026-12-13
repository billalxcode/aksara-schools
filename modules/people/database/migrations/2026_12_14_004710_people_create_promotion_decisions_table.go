package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPromotionDecisionsTable(ctx context.Context) error {
	return schema.Create(ctx, "promotion_decisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("batch_id").References("promotion_batches", "id").CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.ForeignID("from_class_id").References("classes", "id").RestrictOnDelete()
		table.BigInteger("to_class_id").Nullable()
		table.Foreign("to_class_id").References("classes", "id").NullOnDelete()
		table.Enum("decision", "promote", "retain", "graduate")
		table.String("note").Length(255).Nullable()
		table.Timestamp("applied_at").Nullable()
		table.Timestamps()

		table.Unique("batch_id", "student_id")
		table.Index("to_class_id")
	})
}
