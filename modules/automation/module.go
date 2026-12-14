package automation

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/automation/database/migrations"
	"app/modules/automation/database/seeders"
	"app/modules/moduleapi"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "automation",
		Name:              "Otomasi dan Integrasi",
		Description:       "Notifikasi, workflow, custom field, pencarian, pelaporan, impor/ekspor, integrasi, dan pemantauan.",
		Version:           "1",
		Tier:              moduleapi.TierPlatformService,
		Required:          true,
		Dependencies:      []string{"platform", "identity", "documents", "academics"},
		RouteNamePrefix:   "automation.",
		FrontendNamespace: "automation",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionIntegrationsManage, PermissionRulesManage, PermissionCustomFieldsManage, PermissionJobRunsView, PermissionDataMigrationView, PermissionDataMigrationManage},
		Tables:            []string{"notifications", "notification_deliveries", "search_documents", "school_integrations", "automation_rules", "custom_field_definitions", "custom_field_values", "job_runs", "data_migration_runs"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Services(m)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)

	return nil
}

func From(ctx context.Context) *Module {
	return laravel.ServicesOf[*Module](ctx)
}
