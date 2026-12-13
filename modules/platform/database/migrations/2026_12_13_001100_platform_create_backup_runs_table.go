package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBackupRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "backup_runs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Nullable().Constrained().NullOnDelete()
		table.Enum("type", "full", "tenant")
		table.String("storage_path").Length(255).Nullable()
		table.Enum("status", "queued", "processing", "completed", "failed", "cancelled").Default("queued")
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.BigInteger("size_bytes").Nullable()
		table.Timestamps()

		table.Index("school_id", "id")
		table.Index("status")
	})
}
