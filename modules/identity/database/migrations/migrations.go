package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_12_000120_create_school_memberships_table", Run: createSchoolMembershipsTable},
	{Name: "2026_12_12_000200_identity_create_roles_table", Run: createRolesTable},
	{Name: "2026_12_12_000210_identity_create_permissions_table", Run: createPermissionsTable},
	{Name: "2026_12_12_000220_identity_create_role_permissions_table", Run: createRolePermissionsTable},
	{Name: "2026_12_12_000230_identity_add_role_foreign_key_to_school_memberships", Run: addRoleForeignKeyToSchoolMemberships},
	{Name: "2026_12_13_001000_identity_create_consents_table", Run: createConsentsTable},
	{Name: "2026_12_13_001800_identity_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_15_006800_identity_create_user_preferences_table", Run: createUserPreferencesTable},
}
