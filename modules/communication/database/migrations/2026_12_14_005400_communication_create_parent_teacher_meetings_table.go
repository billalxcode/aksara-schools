package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createParentTeacherMeetingsTable(ctx context.Context) error {
	return schema.Create(ctx, "parent_teacher_meetings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("teacher_id").Constrained().CascadeOnDelete()
		table.BigInteger("student_id").Nullable()
		table.Foreign("student_id").References("students", "id").NullOnDelete()
		table.BigInteger("booked_by").Nullable()
		table.Foreign("booked_by").References("users", "id").NullOnDelete()
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.String("location").Length(255).Nullable()
		table.Text("agenda").Nullable()
		table.Text("notes").Nullable()
		table.Enum("status", "available", "booked", "completed", "cancelled").Default("available")
		table.Timestamp("booked_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "teacher_id", "starts_at")
		table.Unique("teacher_id", "starts_at")
	})
}
