package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createConsentsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "consents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("subject_type").Length(50)
		table.String("subject_id").Length(100)
		table.String("purpose").Length(100)
		table.Timestamp("granted_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("school_id", "subject_type", "subject_id")
		table.Index("purpose")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX consents_active_unique ON consents (school_id, subject_type, subject_id, purpose) WHERE revoked_at IS NULL`)

	return err
}
