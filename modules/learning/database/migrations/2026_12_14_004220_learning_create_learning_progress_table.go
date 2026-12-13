package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLearningProgressTable(ctx context.Context) error {
	return schema.Create(ctx, "learning_progress", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("lesson_id").References("learning_lessons", "id").CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.Integer("seconds_spent").Default(0)
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Unique("lesson_id", "student_id")
		table.Index("school_id", "student_id")
	})
}
