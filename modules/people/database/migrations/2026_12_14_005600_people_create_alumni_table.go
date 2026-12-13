package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAlumniTable(ctx context.Context) error {
	if err := schema.Create(ctx, "alumni", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("student_id").Nullable()
		table.Foreign("student_id").References("students", "id").NullOnDelete()
		table.BigInteger("graduation_year_id").Nullable()
		table.Foreign("graduation_year_id").References("academic_years", "id").NullOnDelete()
		table.String("name").Length(150)
		table.String("nisn").Length(30).Nullable()
		table.String("email").Length(150).Nullable()
		table.String("phone").Length(30).Nullable()
		table.Date("graduated_on").Nullable()
		table.Enum("status", "active", "inactive", "archived").Default("active")
		table.Timestamps()

		table.Index("school_id", "graduation_year_id")
		table.Index("school_id", "name")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX alumni_student_unique ON alumni (school_id, student_id) WHERE student_id IS NOT NULL`)

	return err
}
