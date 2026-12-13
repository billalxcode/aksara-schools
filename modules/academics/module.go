package academics

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/academics/database/migrations"
	"app/modules/academics/database/seeders"
	"app/modules/moduleapi"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "academics",
		Name:              "Akademik",
		Description:       "Tahun ajaran, semester, kurikulum, mata pelajaran, kelas, dan kalender akademik.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity"},
		RouteNamePrefix:   "academics.",
		FrontendNamespace: "academics",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionCalendarManage, PermissionStructureManage, PermissionAcademicYearsManage, PermissionCurriculumManage, PermissionSubjectsManage, PermissionClassesManage},
		Tables:            []string{"calendar_events", "grade_levels", "tracks", "departments", "academic_years", "terms", "curricula", "subjects", "subject_grades", "classes"},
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
