package identity

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/modules/identity/database/migrations"
	"app/modules/identity/database/seeders"
	"app/modules/identity/handlers/account"
	"app/modules/identity/permissions"
	"app/modules/moduleapi"
	"app/modules/platform"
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
		Tables:            []string{"school_memberships", "roles", "permissions", "role_permissions"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Services(m)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)
	app.Web(func(route *routing.Router, cfg *config.Config) {
		route.Name("identity.").Middleware(
			platform.RequireTenant{},
			RequireMembership{},
			ShareAccess{},
			platform.ShareTenant{},
		).Get("/account/school", func(r *web.Request) *web.Response {
			membership, _ := MembershipFrom(r)

			return account.ShowSchool(r, membership)
		}).Name("account.school")
	})

	return nil
}

func From(ctx context.Context) *Module {
	return laravel.ServicesOf[*Module](ctx)
}
