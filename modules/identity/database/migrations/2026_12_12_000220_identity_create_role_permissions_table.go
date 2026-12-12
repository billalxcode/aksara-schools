package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolePermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("role_id", "permission_id")
		table.Index("permission_id")
	})
}
