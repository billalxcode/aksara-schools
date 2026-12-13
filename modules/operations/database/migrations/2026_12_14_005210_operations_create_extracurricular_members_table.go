package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExtracurricularMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "extracurricular_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("extracurricular_id").References("extracurriculars", "id").CascadeOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.Date("joined_on")
		table.Date("left_on").Nullable()
		table.Enum("status", "active", "left").Default("active")
		table.Timestamps()

		table.Unique("extracurricular_id", "student_id")
		table.Index("student_id")
	})
}
