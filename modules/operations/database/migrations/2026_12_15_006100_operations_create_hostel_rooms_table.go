package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHostelRoomsTable(ctx context.Context) error {
	return schema.Create(ctx, "hostel_rooms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("code").Length(30)
		table.String("name").Length(100)
		table.Integer("capacity")
		table.Enum("gender", "male", "female", "mixed").Default("mixed")
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("school_id", "code")
	})
}
