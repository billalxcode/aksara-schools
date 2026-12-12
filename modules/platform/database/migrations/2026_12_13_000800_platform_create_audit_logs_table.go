package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Nullable().Constrained().CascadeOnDelete()
		table.ForeignID("actor_id").Nullable()
		table.Foreign("actor_id").References("users", "id").NullOnDelete()
		table.String("actor_type").Length(20).Default("user")
		table.String("action").Length(120)
		table.String("entity_type").Length(100).Nullable()
		table.String("entity_id").Length(100).Nullable()
		table.JSONB("before").Nullable()
		table.JSONB("after").Nullable()
		table.JSONB("changed_fields").Nullable()
		table.String("reason").Length(255).Nullable()
		table.String("ip_address").Length(45).Nullable()
		table.String("user_agent").Length(255).Nullable()
		table.String("correlation_id").Length(100).Nullable()
		table.Enum("source", "web", "api", "cli", "job", "webhook", "system", "support").Default("system")
		table.Timestamp("created_at")

		table.Index("school_id", "id")
		table.Index("action")
		table.Index("actor_id")
		table.Index("created_at")
	})
}
