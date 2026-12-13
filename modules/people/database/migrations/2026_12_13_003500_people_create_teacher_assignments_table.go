package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createTeacherAssignmentsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "teacher_assignments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("teacher_id").Constrained().CascadeOnDelete()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("academic_year_id").Constrained().CascadeOnDelete()
		table.BigInteger("term_id").Nullable()
		table.Foreign("term_id").References("terms", "id").NullOnDelete()
		table.Enum("role", "subject_teacher", "homeroom_teacher", "co_teacher", "team_teaching", "department_lead", "exam_invigilator", "club_coach", "event", "substitute")
		table.Date("started_on")
		table.Date("ended_on").Nullable()
		table.Timestamps()

		table.Index("teacher_id")
		table.Index("class_id")
		table.Index("subject_id")
		table.Index("school_id", "academic_year_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX teacher_assignments_active_unique ON teacher_assignments (teacher_id, class_id, subject_id, role) WHERE ended_on IS NULL`)

	return err
}
