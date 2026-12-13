package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFacilitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "facilities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Enum("type", "classroom", "lab", "library", "hall", "gym", "studio", "office", "meeting", "canteen", "dormitory", "other")
		table.Integer("capacity").Default(0)
		table.String("location").Length(150).Nullable()
		table.Enum("status", "active", "maintenance", "inactive").Default("active")
		table.Timestamps()

		table.Unique("school_id", "code")
		table.Index("school_id", "type")
	})
}
