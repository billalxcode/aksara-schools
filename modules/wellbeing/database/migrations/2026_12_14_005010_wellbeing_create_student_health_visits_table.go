package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudentHealthVisitsTable(ctx context.Context) error {
	return schema.Create(ctx, "student_health_visits", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.Timestamp("visited_at")
		table.Text("complaint")
		table.Text("action").Nullable()
		table.BigInteger("attended_by").Nullable()
		table.Foreign("attended_by").References("users", "id").NullOnDelete()
		table.Enum("status", "open", "treated", "referred", "closed").Default("open")
		table.Timestamp("resolved_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "student_id")
		table.Index("status")
	})
}
