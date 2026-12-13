package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLeaveRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "leave_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("leave_type_id").Constrained().RestrictOnDelete()
		table.BigInteger("student_id").Nullable()
		table.Foreign("student_id").References("students", "id").CascadeOnDelete()
		table.BigInteger("teacher_id").Nullable()
		table.Foreign("teacher_id").References("teachers", "id").CascadeOnDelete()
		table.BigInteger("staff_id").Nullable()
		table.Foreign("staff_id").References("staff", "id").CascadeOnDelete()
		table.Date("starts_on")
		table.Date("ends_on")
		table.Text("reason")
		table.Enum("status", "pending", "approved", "rejected", "cancelled").Default("pending")
		table.BigInteger("decided_by").Nullable()
		table.Foreign("decided_by").References("users", "id").NullOnDelete()
		table.Timestamp("decided_at").Nullable()
		table.String("decision_note").Length(255).Nullable()
		table.Timestamps()

		table.Check("leave_requests_requester_check",
			"(CASE WHEN student_id IS NOT NULL THEN 1 ELSE 0 END + CASE WHEN teacher_id IS NOT NULL THEN 1 ELSE 0 END + CASE WHEN staff_id IS NOT NULL THEN 1 ELSE 0 END) = 1")
		table.Index("school_id", "status")
		table.Index("student_id", "starts_on")
		table.Index("teacher_id", "starts_on")
		table.Index("staff_id", "starts_on")
	})
}
