package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSubjectGradesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "subject_grades", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("grade_level_id").Constrained().CascadeOnDelete()
		table.BigInteger("track_id").Nullable()
		table.Foreign("track_id").References("tracks", "id").NullOnDelete()
		table.Timestamps()

		table.Index("grade_level_id")
		table.Index("track_id")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX subject_grades_no_track_unique ON subject_grades (subject_id, grade_level_id) WHERE track_id IS NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX subject_grades_track_unique ON subject_grades (subject_id, grade_level_id, track_id) WHERE track_id IS NOT NULL`)

	return err
}
