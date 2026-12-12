package identity_test

import (
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/identity"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func provisionInput() identity.ProvisionSchoolInput {
	return identity.ProvisionSchoolInput{
		School: platform.CreateSchoolInput{
			Name: "SMA Negeri 1",
			Slug: "sman-1",
			Type: platformmodels.SchoolTypeSMA,
		},
		Admin: identity.ProvisionAdminInput{
			Name:     "Budi",
			Email:    "budi@example.com",
			Password: "rahasia-sekali",
		},
	}
}

func TestProvisionSchoolInputValidation(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	cases := map[string]func(*identity.ProvisionSchoolInput){
		"empty admin name": func(in *identity.ProvisionSchoolInput) { in.Admin.Name = " " },
		"invalid email":    func(in *identity.ProvisionSchoolInput) { in.Admin.Email = "bukan-email" },
		"short password":   func(in *identity.ProvisionSchoolInput) { in.Admin.Password = "pendek" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := provisionInput()
			change(&in)

			if _, err := identity.ProvisionSchool(client.Context(), in); !isStatus(err, 422) {
				t.Fatalf("ProvisionSchool() error = %v, want 422", err)
			}
		})
	}
}

func TestProvisionSchoolCreatesTenantAndAdmin(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	result, err := identity.ProvisionSchool(client.Context(), provisionInput())
	if err != nil {
		t.Fatal(err)
	}

	if result.School.ID == 0 || result.Admin.ID == 0 || result.Membership.ID == 0 {
		t.Fatalf("provisioned = %+v, want saved school, admin, and membership", result)
	}
	if result.Admin.Email != "budi@example.com" {
		t.Fatalf("admin email = %q, want it lowercased", result.Admin.Email)
	}
	if result.Membership.RoleID == nil {
		t.Fatal("the admin membership has no role")
	}
	role, err := model.Query[identitymodels.Role]().WhereEq("id", *result.Membership.RoleID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if role.Key != "school_admin" || role.SchoolID != nil {
		t.Fatalf("role = %+v, want the built-in school_admin", role)
	}

	domain, err := model.Query[platformmodels.SchoolDomain]().WhereEq("school_id", result.School.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if domain.Domain != "sman-1.example.com" || !domain.IsPrimary {
		t.Fatalf("domain = %+v, want the primary sman-1.example.com", domain)
	}
}

func TestProvisionSchoolRollsBackOnFailure(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")
	taken := client.Create(corefactories.User)

	in := provisionInput()
	in.Admin.Email = taken.Email

	if _, err := identity.ProvisionSchool(client.Context(), in); !isStatus(err, 422) {
		t.Fatalf("ProvisionSchool() error = %v, want 422", err)
	}

	schools, err := model.Query[platformmodels.School]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	domains, err := model.Query[platformmodels.SchoolDomain]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	memberships, err := model.Query[identitymodels.SchoolMembership]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if schools != 0 || domains != 0 || memberships != 0 {
		t.Fatalf("left schools=%d domains=%d memberships=%d, want none", schools, domains, memberships)
	}
}

func TestProvisionRequiresBuiltInRole(t *testing.T) {
	client := testkit.New(t)

	if _, err := identity.ProvisionSchool(client.Context(), provisionInput()); !isStatus(err, 422) {
		t.Fatalf("ProvisionSchool() error = %v, want 422", err)
	}

	schools, err := model.Query[platformmodels.School]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if schools != 0 {
		t.Fatalf("left %d schools, want none", schools)
	}
}

func TestProvisionHashesPassword(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	result, err := identity.ProvisionSchool(client.Context(), provisionInput())
	if err != nil {
		t.Fatal(err)
	}

	if result.Admin.Password == "rahasia-sekali" {
		t.Fatal("the password is stored in plain text")
	}
	if !hash.Check("rahasia-sekali", result.Admin.Password) {
		t.Fatal("the stored hash does not match the password")
	}
}

func TestProvisionRejectsDuplicateSlug(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	if _, err := identity.ProvisionSchool(client.Context(), provisionInput()); err != nil {
		t.Fatal(err)
	}

	in := provisionInput()
	in.Admin.Email = "siti@example.com"
	if _, err := identity.ProvisionSchool(client.Context(), in); !isStatus(err, 422) {
		t.Fatalf("ProvisionSchool() error = %v, want 422", err)
	}

	users, err := model.Query[appmodels.User]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if users != 1 {
		t.Fatalf("users = %d, want only the first admin", users)
	}
}

func TestProvisionDoesNotGrantPlatformAccess(t *testing.T) {
	client := testkit.New(t)
	client.Seed("identity:roles")

	result, err := identity.ProvisionSchool(client.Context(), provisionInput())
	if err != nil {
		t.Fatal(err)
	}
	other := client.Create(platformfactories.School)

	exists, err := model.Query[identitymodels.SchoolMembership]().
		WhereEq("school_id", other.ID).
		WhereEq("user_id", result.Admin.ID).
		Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("the provisioned admin got a membership in another school")
	}
}
