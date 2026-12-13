package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudentHealthNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "student_health_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.Enum("category", "allergy", "condition", "medication", "immunization", "restriction", "other")
		table.Text("description")
		table.Date("recorded_on")
		table.BigInteger("recorded_by").Nullable()
		table.Foreign("recorded_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "student_id")
	})
}
