package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_12_000100_create_schools_table", Run: createSchoolsTable},
	{Name: "2026_12_12_000110_create_school_domains_table", Run: createSchoolDomainsTable},
	{Name: "2026_12_12_000300_platform_create_school_settings_table", Run: createSchoolSettingsTable},
	{Name: "2026_12_12_000310_platform_create_platform_admins_table", Run: createPlatformAdminsTable},
	{Name: "2026_12_12_000400_platform_create_plans_table", Run: createPlansTable},
	{Name: "2026_12_12_000410_platform_create_school_subscriptions_table", Run: createSchoolSubscriptionsTable},
	{Name: "2026_12_12_000500_platform_create_school_modules_table", Run: createSchoolModulesTable},
	{Name: "2026_12_12_000510_platform_create_feature_flags_table", Run: createFeatureFlagsTable},
	{Name: "2026_12_12_000600_platform_create_school_branding_table", Run: createSchoolBrandingTable},
	{Name: "2026_12_13_000700_platform_add_verification_token_to_school_domains", Run: addVerificationTokenToSchoolDomains},
	{Name: "2026_12_13_000800_platform_create_audit_logs_table", Run: createAuditLogsTable},
	{Name: "2026_12_13_000900_platform_create_security_events_table", Run: createSecurityEventsTable},
	{Name: "2026_12_13_001100_platform_create_backup_runs_table", Run: createBackupRunsTable},
	{Name: "2026_12_13_002000_platform_create_school_onboarding_steps_table", Run: createSchoolOnboardingStepsTable},
	{Name: "2026_12_15_007000_platform_create_releases_table", Run: createReleasesTable},
}
