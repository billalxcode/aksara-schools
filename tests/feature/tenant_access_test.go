package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	identityfactories "app/modules/identity/database/factories"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestProbeSharesRoleAndPermissions(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	permission := client.Create(identityfactories.Permission)
	role := client.Create(identityfactories.Role.For("school", tenant.school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))

	if err := model.Update(client.Context(), &tenant.membership, db.Values{"role_id": role.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("access.role.key", role.Key).
		AssertProp("access.permissions", []string{permission.Key})
}

func TestProbeSharesNullRole(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("access.role", nil).
		AssertProp("access.permissions", []string{})
}

func TestProbeDoesNotShareAnotherSchoolsRole(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	other := newTenant(t, client, "lain.example.com")

	// The assignment action rejects this, but even a corrupted direct write
	// must not leak the other school's role or permissions.
	role := client.Create(identityfactories.Role.For("school", other.school))
	if err := model.Update(client.Context(), &tenant.membership, db.Values{"role_id": role.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("access.role", nil).
		AssertProp("access.permissions", []string{})
}

func TestProbeSharesBranding(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("branding.school_name", tenant.school.Name).
		AssertProp("branding.display_name", tenant.school.Name).
		AssertProp("branding.theme", "default")
}

func TestProbeSharesSchoolBranding(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.Create(platformfactories.SchoolBranding.For("school", tenant.school), func(branding *platformmodels.SchoolBranding) {
		branding.DisplayName = new("SMAN Satu")
		branding.Theme = "warm"
	})

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("branding.display_name", "SMAN Satu").
		AssertProp("branding.theme", "warm")
}
