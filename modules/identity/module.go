package identity

import (
	"context"

	laravel "go.laravel.com"

	"app/modules/identity/database/migrations"
	"app/modules/identity/database/seeders"
	"app/modules/identity/permissions"
	"app/modules/moduleapi"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "identity",
		Name:              "Identitas dan Akses",
		Description:       "Akun pengguna, keanggotaan sekolah, autentikasi, MFA, peran, izin, dan persetujuan.",
		Version:           "1",
		Tier:              moduleapi.TierCore,
		Required:          true,
		Dependencies:      []string{"platform"},
		RouteNamePrefix:   "identity.",
		FrontendNamespace: "identity",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    permissions.Keys(),
		Tables:            []string{"school_memberships", "roles", "permissions", "role_permissions", "consents", "api_tokens", "user_preferences"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Services(m)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)
	app.Web(WebRoutes)

	return nil
}

func From(ctx context.Context) *Module {
	return laravel.ServicesOf[*Module](ctx)
}
