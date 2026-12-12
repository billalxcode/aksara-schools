package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createFeatureFlagsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "feature_flags", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Nullable().Constrained().CascadeOnDelete()
		table.String("key").Length(80)
		table.Boolean("enabled").Default(false)
		table.Integer("rollout_percent").Default(100)
		table.Timestamps()

		table.Check("feature_flags_rollout_percent_check", "rollout_percent >= 0 AND rollout_percent <= 100")
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `CREATE UNIQUE INDEX feature_flags_key_platform_unique ON feature_flags ("key") WHERE school_id IS NULL`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX feature_flags_school_key_unique ON feature_flags (school_id, "key") WHERE school_id IS NOT NULL`)

	return err
}
