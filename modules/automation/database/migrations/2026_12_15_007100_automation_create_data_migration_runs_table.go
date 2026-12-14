package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDataMigrationRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "data_migration_runs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("source_system").Length(100)
		table.BigInteger("source_file_id").Nullable()
		table.Foreign("source_file_id").References("files", "id").NullOnDelete()
		table.JSONB("mapping").Nullable()
		table.Enum("status", "pending", "running", "completed", "failed").Default("pending")
		table.JSONB("counts").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Text("error").Nullable()
		table.BigInteger("created_by").Nullable()
		table.Foreign("created_by").References("users", "id").NullOnDelete()
		table.Timestamps()

		table.Index("school_id", "status")
		table.Index("source_file_id")
	})
}
