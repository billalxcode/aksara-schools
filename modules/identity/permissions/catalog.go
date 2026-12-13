// Package permissions is the identity module's permission catalog.
package permissions

// Permission describes one capability the identity module enforces.
type Permission struct {
	Key         string
	Area        string
	Description string
}

const (
	MembershipsView   = "identity.memberships.view"
	MembershipsManage = "identity.memberships.manage"
	RolesView         = "identity.roles.view"
	RolesManage       = "identity.roles.manage"
	PermissionsView   = "identity.permissions.view"
	ConsentsManage    = "identity.consents.manage"
	APITokensManage   = "identity.api_tokens.manage"
)

// All lists every permission the identity module declares. Seeder
// identity:permissions stores them in the permissions table.
var All = []Permission{
	{Key: MembershipsView, Area: "users", Description: "Melihat anggota sekolah."},
	{Key: MembershipsManage, Area: "users", Description: "Mengelola anggota sekolah dan penugasan role."},
	{Key: RolesView, Area: "users", Description: "Melihat role sekolah."},
	{Key: RolesManage, Area: "users", Description: "Mengelola custom role dan pemetaan permission."},
	{Key: PermissionsView, Area: "users", Description: "Melihat katalog permission."},
	{Key: ConsentsManage, Area: "privacy", Description: "Mengelola consent privasi data."},
	{Key: APITokensManage, Area: "users", Description: "Mengelola token API sekolah."},
}

// Keys returns the catalog's keys in declaration order.
func Keys() []string {
	keys := make([]string, len(All))
	for i, permission := range All {
		keys[i] = permission.Key
	}

	return keys
}
