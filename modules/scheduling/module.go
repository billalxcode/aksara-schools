package scheduling

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/moduleapi"
	"app/modules/scheduling/database/migrations"
	"app/modules/scheduling/database/seeders"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "scheduling",
		Name:              "Jadwal dan Kehadiran",
		Description:       "Jadwal pelajaran, pengecualian, guru pengganti, kehadiran, cuti, dan izin.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity", "academics", "people"},
		RouteNamePrefix:   "scheduling.",
		FrontendNamespace: "scheduling",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionTimetableManage, PermissionSubstitutesManage, PermissionAttendanceManage, PermissionLeaveManage},
		Tables:            []string{"timetable_periods", "schedules", "substitute_assignments", "attendance_records", "employee_attendances", "leave_types", "leave_requests"},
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
