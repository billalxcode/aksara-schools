package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createClassesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "classes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.ForeignID("grade_level_id").Constrained().RestrictOnDelete()
		table.BigInteger("track_id").Nullable()
		table.Foreign("track_id").References("tracks", "id").NullOnDelete()
		table.String("section").Length(10)
		table.String("code").Length(30)
		table.String("display_name").Length(100)
		table.Integer("capacity")
		table.Enum("status", "active", "inactive").Default("active")
		table.Timestamps()

		table.Unique("school_id", "academic_year_id", "code")
		table.Index("school_id", "academic_year_id")
		table.Index("grade_level_id")
		table.Index("track_id")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX classes_no_track_unique ON classes (school_id, academic_year_id, grade_level_id, section) WHERE track_id IS NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX classes_track_unique ON classes (school_id, academic_year_id, grade_level_id, section, track_id) WHERE track_id IS NOT NULL`)

	return err
}
