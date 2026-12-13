package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSchoolOnboardingStepsTable(ctx context.Context) error {
	return schema.Create(ctx, "school_onboarding_steps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("step_key").Length(60)
		table.Enum("status", "pending", "completed", "skipped").Default("pending")
		table.Timestamp("completed_at").Nullable()
		table.ForeignID("completed_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Unique("school_id", "step_key")
	})
}
