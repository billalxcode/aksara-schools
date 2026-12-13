package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_001500_documents_create_files_table", Run: createFilesTable},
}
