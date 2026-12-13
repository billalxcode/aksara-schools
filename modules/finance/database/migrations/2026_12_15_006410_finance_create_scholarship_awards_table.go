package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createScholarshipAwardsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "scholarship_awards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("program_id").References("scholarship_programs", "id").RestrictOnDelete()
		table.ForeignID("student_id").Constrained().CascadeOnDelete()
		table.BigInteger("academic_year_id").Nullable()
		table.Foreign("academic_year_id").References("academic_years", "id").NullOnDelete()
		table.Date("awarded_on")
		table.Date("ended_on").Nullable()
		table.Enum("status", "active", "ended", "revoked").Default("active")
		table.String("note").Length(255).Nullable()
		table.Timestamps()

		table.Index("school_id", "student_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX scholarship_awards_active_unique ON scholarship_awards (program_id, student_id) WHERE ended_on IS NULL`)

	return err
}
