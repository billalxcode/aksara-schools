package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAssignmentSubmissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "assignment_submissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("assignment_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.Text("content").Nullable()
		table.String("link").Length(255).Nullable()
		table.BigInteger("file_id").Nullable()
		table.Foreign("file_id").References("files", "id").NullOnDelete()
		table.Timestamp("submitted_at")
		table.Enum("status", "submitted", "late", "graded").Default("submitted")
		table.Decimal("score", 6, 2).Nullable()
		table.Text("feedback").Nullable()
		table.BigInteger("graded_by").Nullable()
		table.Foreign("graded_by").References("users", "id").NullOnDelete()
		table.Timestamp("graded_at").Nullable()
		table.Timestamps()

		table.Unique("assignment_id", "student_id")
		table.Index("school_id", "student_id")
	})
}
