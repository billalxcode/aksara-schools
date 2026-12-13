package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubjectsTable(ctx context.Context) error {
	return schema.Create(ctx, "subjects", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("curriculum_id").Nullable().References("curricula", "id").NullOnDelete()
		table.ForeignID("department_id").Nullable().References("departments", "id").NullOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.String("short_name").Length(30).Nullable()
		table.Text("description").Nullable()
		table.Enum("type", "core", "elective", "track", "religious", "remedial", "enrichment", "extracurricular", "practice", "custom")
		table.Integer("weekly_periods").Default(2)
		table.Boolean("requires_double_period").Default(false)
		table.Boolean("requires_lab").Default(false)
		table.String("room_type").Length(40).Nullable()
		table.Enum("status", "active", "inactive").Default("active")
		table.Timestamps()

		table.Unique("school_id", "code")
		table.Index("curriculum_id")
		table.Index("department_id")
	})
}
