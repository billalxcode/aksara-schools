package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlatformAdminsTable(ctx context.Context) error {
	return schema.Create(ctx, "platform_admins", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Unique("user_id")
		table.Enum("role", "admin", "support")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}
