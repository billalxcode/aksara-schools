package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLibraryBooksTable(ctx context.Context) error {
	if err := schema.Create(ctx, "library_books", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("school_id").Constrained().CascadeOnDelete()
		table.String("title").Length(200)
		table.String("author").Length(150).Nullable()
		table.String("isbn").Length(20).Nullable()
		table.String("category").Length(60).Nullable()
		table.Timestamps()

		table.Index("school_id", "title")
	}); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `CREATE UNIQUE INDEX library_books_isbn_unique ON library_books (school_id, isbn) WHERE isbn IS NOT NULL`)

	return err
}
