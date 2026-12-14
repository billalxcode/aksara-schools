package platform

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/middleware"

	"app/modules/moduleapi"
	"app/modules/platform/database/migrations"
	"app/modules/platform/database/seeders"
)

type Module struct{}

func New() *Module {
	return &Module{}
}

func (*Module) Metadata() moduleapi.Metadata {
	return moduleapi.Metadata{
		Key:               "platform",
		Name:              "Platform",
		Description:       "Sekolah, domain, konfigurasi platform, paket langganan, entitlement, dan branding.",
		Version:           "1",
		Tier:              moduleapi.TierCore,
		Required:          true,
		RouteNamePrefix:   "platform.",
		FrontendNamespace: "platform",
		DataPolicy:        moduleapi.DataBlocked,
		PermissionKeys:    []string{PermissionSchoolUpdate, PermissionSettingsUpdate, PermissionBrandingUpdate, PermissionDomainsManage, PermissionLocalizationUpdate, PermissionAuditView, PermissionBackupsManage},
		Tables:            []string{"schools", "school_domains", "school_settings", "platform_admins", "plans", "school_subscriptions", "school_modules", "feature_flags", "school_branding", "audit_logs", "security_events", "backup_runs", "school_onboarding_steps", "releases"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Middleware(func(m *laravel.Middleware) {
		m.Replace(middleware.TrustHosts{Hosts: []string{"*"}})
		m.Global.Append(ResolveTenant{}, SecurityHeaders{})
	})
	app.Services(m)
	app.Migrations(migrations.All...)
	app.Seeders(seeders.All...)

	return nil
}

func From(ctx context.Context) *Module {
	return laravel.ServicesOf[*Module](ctx)
}
