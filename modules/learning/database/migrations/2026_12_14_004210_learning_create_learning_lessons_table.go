package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLearningLessonsTable(ctx context.Context) error {
	return schema.Create(ctx, "learning_lessons", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("course_id").References("learning_courses", "id").CascadeOnDelete()
		table.String("title").Length(150)
		table.Text("content").Nullable()
		table.Integer("position")
		table.Enum("status", "draft", "published", "archived").Default("draft")
		table.Timestamp("release_at").Nullable()
		table.Timestamps()

		table.Unique("course_id", "position")
	})
}
