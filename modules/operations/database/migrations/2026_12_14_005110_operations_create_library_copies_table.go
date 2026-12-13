package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLibraryCopiesTable(ctx context.Context) error {
	return schema.Create(ctx, "library_copies", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.ForeignID("book_id").References("library_books", "id").CascadeOnDelete()
		table.String("copy_code").Length(40)
		table.Enum("status", "available", "borrowed", "reserved", "lost", "damaged", "retired").Default("available")
		table.Timestamps()

		table.Unique("school_id", "copy_code")
		table.Index("book_id")
	})
}
