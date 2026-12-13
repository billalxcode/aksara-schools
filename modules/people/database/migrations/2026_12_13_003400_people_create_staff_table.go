package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStaffTable(ctx context.Context) error {
	return schema.Create(ctx, "staff", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id").Nullable()
		table.Foreign("user_id").References("users", "id").NullOnDelete()
		table.BigInteger("photo_file_id").Nullable()
		table.Foreign("photo_file_id").References("files", "id").NullOnDelete()
		table.BigInteger("department_id").Nullable()
		table.Foreign("department_id").References("departments", "id").NullOnDelete()
		table.String("employee_number").Length(30)
		table.String("name").Length(150)
		table.Enum("gender", "male", "female")
		table.Date("date_of_birth").Nullable()
		table.String("email").Length(150).Nullable()
		table.String("phone").Length(30).Nullable()
		table.String("position").Length(100)
		table.Enum("employment_type", "permanent", "temporary", "contract", "honorary", "intern", "retired", "part_time", "volunteer")
		table.Enum("employment_status", "active", "inactive", "suspended", "on_leave", "resigned", "retired", "archived").Default("active")
		table.Date("joined_on").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Unique("school_id", "employee_number")
		table.Index("school_id", "employment_status")
		table.Index("user_id")
		table.Index("department_id")
	})
}
