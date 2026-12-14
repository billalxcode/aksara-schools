package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_15_007100_automation_create_data_migration_runs_table", Run: createDataMigrationRunsTable},
	{Name: "2026_12_15_006900_automation_create_job_runs_table", Run: createJobRunsTable},
	{Name: "2026_12_13_001200_automation_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_13_001210_automation_create_notification_deliveries_table", Run: createNotificationDeliveriesTable},
	{Name: "2026_12_13_001700_automation_create_search_documents_table", Run: createSearchDocumentsTable},
	{Name: "2026_12_13_001900_automation_create_school_integrations_table", Run: createSchoolIntegrationsTable},
	{Name: "2026_12_13_002100_automation_create_automation_rules_table", Run: createAutomationRulesTable},
	{Name: "2026_12_13_002200_automation_create_custom_field_definitions_table", Run: createCustomFieldDefinitionsTable},
	{Name: "2026_12_13_002210_automation_create_custom_field_values_table", Run: createCustomFieldValuesTable},
}
