package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAssessmentScoresTable(ctx context.Context) error {
	return schema.Create(ctx, "assessment_scores", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("assessment_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.Decimal("score", 6, 2).Nullable()
		table.BigInteger("graded_by").Nullable()
		table.Foreign("graded_by").References("users", "id").NullOnDelete()
		table.Timestamp("graded_at").Nullable()
		table.Timestamps()

		table.Unique("assessment_id", "student_id")
		table.Index("school_id", "student_id")
	})
}
