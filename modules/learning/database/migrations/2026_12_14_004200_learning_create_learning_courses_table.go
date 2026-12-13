package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLearningCoursesTable(ctx context.Context) error {
	return schema.Create(ctx, "learning_courses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("teacher_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.String("title").Length(150)
		table.Text("description").Nullable()
		table.Enum("status", "draft", "published", "scheduled", "archived").Default("draft")
		table.Timestamp("release_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "class_id")
		table.Index("subject_id")
		table.Index("teacher_id")
	})
}
