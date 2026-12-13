package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createTeachersTable(ctx context.Context) error {
	if err := schema.Create(ctx, "teachers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id").Nullable()
		table.Foreign("user_id").References("users", "id").NullOnDelete()
		table.BigInteger("photo_file_id").Nullable()
		table.Foreign("photo_file_id").References("files", "id").NullOnDelete()
		table.String("employee_number").Length(30)
		table.String("nuptk").Length(30).Nullable()
		table.String("name").Length(150)
		table.Enum("gender", "male", "female")
		table.Date("date_of_birth").Nullable()
		table.String("email").Length(150).Nullable()
		table.String("phone").Length(30).Nullable()
		table.Enum("employment_type", "permanent", "temporary", "contract", "honorary", "intern", "retired", "part_time", "volunteer")
		table.Enum("employment_status", "active", "inactive", "suspended", "on_leave", "resigned", "retired", "archived").Default("active")
		table.Date("joined_on").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Unique("school_id", "employee_number")
		table.Index("school_id", "employment_status")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX teachers_nuptk_unique ON teachers (school_id, nuptk) WHERE nuptk IS NOT NULL`)

	return err
}
