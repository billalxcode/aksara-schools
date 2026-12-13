package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAssignmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("teacher_id").Constrained().CascadeOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.String("title").Length(150)
		table.Text("instructions").Nullable()
		table.Date("assigned_on")
		table.Timestamp("due_at")
		table.Decimal("max_score", 6, 2).Nullable()
		table.Enum("status", "draft", "published", "closed", "archived").Default("draft")
		table.Timestamps()

		table.Index("school_id", "class_id")
		table.Index("subject_id")
		table.Index("teacher_id")
	})
}
