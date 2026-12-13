package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createJobRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "job_runs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Nullable().Constrained().NullOnDelete()
		table.String("job_name").Length(150)
		table.Enum("status", "started", "succeeded", "failed", "skipped").Default("started")
		table.Timestamp("started_at")
		table.Timestamp("finished_at").Nullable()
		table.Text("error").Nullable()
		table.Timestamps()

		table.Index("school_id", "job_name")
		table.Index("status")
		table.Index("started_at")
	})
}
