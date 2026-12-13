package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_001500_documents_create_files_table", Run: createFilesTable},
	{Name: "2026_12_13_002300_documents_create_document_templates_table", Run: createDocumentTemplatesTable},
	{Name: "2026_12_13_002310_documents_create_generated_documents_table", Run: createGeneratedDocumentsTable},
}
