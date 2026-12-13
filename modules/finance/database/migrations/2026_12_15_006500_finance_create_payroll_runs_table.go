package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPayrollRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "payroll_runs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("period").Length(20)
		table.Enum("status", "draft", "processed", "paid", "cancelled").Default("draft")
		table.Timestamp("processed_at").Nullable()
		table.String("note").Length(255).Nullable()
		table.Timestamps()

		table.Unique("school_id", "period")
	})
}
