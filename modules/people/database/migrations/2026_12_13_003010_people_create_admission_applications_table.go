package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAdmissionApplicationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "admission_applications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("admission_period_id").Constrained().CascadeOnDelete()
		table.String("application_number").Length(30).Nullable()
		table.String("student_name").Length(150)
		table.Enum("gender", "male", "female")
		table.Date("date_of_birth")
		table.String("guardian_name").Length(150)
		table.String("guardian_email").Length(150)
		table.String("guardian_phone").Length(30)
		table.Text("address").Nullable()
		table.String("previous_school").Length(150).Nullable()
		table.Enum("status", "draft", "submitted", "documents_pending", "verification", "waitlisted", "accepted", "rejected", "offered", "offer_accepted", "offer_declined", "enrolled", "withdrawn", "expired", "archived").Default("draft")
		table.Timestamp("submitted_at").Nullable()
		table.Timestamp("decided_at").Nullable()
		table.Timestamps()

		table.Index("admission_period_id", "status")
		table.Index("school_id", "status")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX admission_applications_number_unique ON admission_applications (school_id, application_number) WHERE application_number IS NOT NULL`)

	return err
}
