package documents

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/documents/database/migrations"
	"app/modules/documents/database/seeders"
	"app/modules/moduleapi"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "documents",
		Name:              "Dokumen",
		Description:       "Berkas, templat, dokumen terbit, tanda tangan, stempel, dan verifikasi.",
		Version:           "1",
		Tier:              moduleapi.TierPlatformService,
		Required:          true,
		Dependencies:      []string{"platform", "identity"},
		RouteNamePrefix:   "documents.",
		FrontendNamespace: "documents",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionFilesView, PermissionFilesManage, PermissionTemplatesManage},
		Tables:            []string{"files", "document_templates", "generated_documents"},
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
