package communication

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/communication/database/migrations"
	"app/modules/communication/database/seeders"
	"app/modules/moduleapi"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "communication",
		Name:              "Komunikasi",
		Description:       "Pengumuman, pesan, pertemuan orang tua guru, dan kalender bersama.",
		Version:           "1",
		Tier:              moduleapi.TierDomain,
		Required:          false,
		Dependencies:      []string{"platform", "identity", "academics", "people"},
		RouteNamePrefix:   "communication.",
		FrontendNamespace: "communication",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionAnnouncementsManage, PermissionEventsView, PermissionEventsManage, PermissionMeetingsView, PermissionMeetingsManage},
		Tables:            []string{"conversations", "conversation_members", "messages", "announcements", "announcement_recipients", "school_events", "event_registrations", "parent_teacher_meetings"},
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
