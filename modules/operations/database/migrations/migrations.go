package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_14_005100_operations_create_library_books_table", Run: createLibraryBooksTable},
	{Name: "2026_12_14_005110_operations_create_library_copies_table", Run: createLibraryCopiesTable},
	{Name: "2026_12_14_005120_operations_create_library_loans_table", Run: createLibraryLoansTable},
}
