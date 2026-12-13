package wellbeing

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/moduleapi"
	"app/modules/wellbeing/database/migrations"
	"app/modules/wellbeing/database/seeders"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "wellbeing",
		Name:              "Kesejahteraan Siswa",
		Description:       "Disiplin, konseling, kesehatan siswa, dan kunjungan UKS.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity", "people"},
		RouteNamePrefix:   "wellbeing.",
		FrontendNamespace: "wellbeing",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionCounselingView, PermissionCounselingManage, PermissionHealthView, PermissionHealthManage},
		Tables:            []string{"counseling_cases", "counseling_sessions", "student_health_notes", "student_health_visits"},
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
