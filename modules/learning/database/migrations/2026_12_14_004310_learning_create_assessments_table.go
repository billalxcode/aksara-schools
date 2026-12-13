package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAssessmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "assessments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("teacher_id").Constrained().CascadeOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.BigInteger("category_id").Nullable()
		table.Foreign("category_id").References("assessment_categories", "id").NullOnDelete()
		table.String("title").Length(150)
		table.Enum("type", "formative", "summative", "quiz", "midterm", "final", "practical", "project", "remedial", "makeup", "custom")
		table.Decimal("max_score", 6, 2)
		table.Timestamp("scheduled_at").Nullable()
		table.Enum("status", "draft", "published", "locked", "archived").Default("draft")
		table.Timestamps()

		table.Index("school_id", "class_id")
		table.Index("subject_id")
		table.Index("teacher_id")
		table.Index("category_id")
	})
}
