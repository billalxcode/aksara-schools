package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createStudentsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "students", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("class_id").Nullable()
		table.Foreign("class_id").References("classes", "id").NullOnDelete()
		table.BigInteger("photo_file_id").Nullable()
		table.Foreign("photo_file_id").References("files", "id").NullOnDelete()
		table.String("nis").Length(30)
		table.String("nisn").Length(30).Nullable()
		table.String("name").Length(150)
		table.String("preferred_name").Length(100).Nullable()
		table.Enum("gender", "male", "female")
		table.Date("date_of_birth")
		table.Date("admission_date").Nullable()
		table.Enum("status", "prospective", "applicant", "accepted", "enrolled", "active", "inactive", "suspended", "transferred_in", "transferred_out", "withdrawn", "graduated", "alumni", "archived").Default("active")
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Unique("school_id", "nis")
		table.Index("school_id", "class_id")
		table.Index("school_id", "status")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX students_nisn_unique ON students (school_id, nisn) WHERE nisn IS NOT NULL`)

	return err
}
