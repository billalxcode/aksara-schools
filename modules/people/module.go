package people

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/moduleapi"
	"app/modules/people/database/migrations"
	"app/modules/people/database/seeders"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "people",
		Name:              "Siswa, Guru, dan Staf",
		Description:       "Data siswa, wali, guru, staf, penerimaan, enrollment, penugasan, dan alumni.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity", "academics", "documents"},
		RouteNamePrefix:   "people.",
		FrontendNamespace: "people",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionStudentsView, PermissionStudentsManage, PermissionAdmissionsManage, PermissionEnrollmentsManage, PermissionGuardiansView, PermissionGuardiansManage, PermissionTeachersView, PermissionTeachersManage, PermissionStaffView, PermissionStaffManage, PermissionTeacherAssignmentsManage},
		Tables:            []string{"students", "admission_periods", "admission_applications", "enrollments", "guardians", "student_guardians", "teachers", "staff", "teacher_assignments"},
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
