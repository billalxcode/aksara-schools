package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSchoolSubscriptionsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "school_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("plan_id").Constrained().RestrictOnDelete()
		table.String("contract_no").Length(60).Nullable()
		table.Enum("status", "active", "cancelled").Default("active")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at").Nullable()
		table.JSONB("price_snapshot")
		table.Timestamps()

		table.Unique("school_id", "id")
		table.Index("school_id")
		table.Index("plan_id")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX school_subscriptions_contract_no_unique ON school_subscriptions (contract_no) WHERE contract_no IS NOT NULL`)

	return err
}
