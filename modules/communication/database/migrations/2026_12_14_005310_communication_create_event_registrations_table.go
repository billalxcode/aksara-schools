package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEventRegistrationsTable(ctx context.Context) error {
	return schema.Create(ctx, "event_registrations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("event_id").References("school_events", "id").CascadeOnDelete()
		table.BigInteger("student_id").Nullable()
		table.Foreign("student_id").References("students", "id").CascadeOnDelete()
		table.BigInteger("teacher_id").Nullable()
		table.Foreign("teacher_id").References("teachers", "id").CascadeOnDelete()
		table.BigInteger("staff_id").Nullable()
		table.Foreign("staff_id").References("staff", "id").CascadeOnDelete()
		table.Integer("ticket_count").Default(1)
		table.Enum("status", "registered", "waitlisted", "attended", "cancelled").Default("registered")
		table.Timestamp("registered_at")
		table.Timestamps()

		table.Check("event_registrations_attendee_check",
			"(CASE WHEN student_id IS NOT NULL THEN 1 ELSE 0 END + CASE WHEN teacher_id IS NOT NULL THEN 1 ELSE 0 END + CASE WHEN staff_id IS NOT NULL THEN 1 ELSE 0 END) = 1")
		table.Index("event_id", "status")
	})
}
