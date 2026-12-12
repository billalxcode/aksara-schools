package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(120).Unique()
		table.String("area").Length(40)
		table.String("description").Length(255)
		table.Timestamps()
	})
}
