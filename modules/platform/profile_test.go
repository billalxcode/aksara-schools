package platform_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestUpdateSchoolProfile(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	updated, err := platform.UpdateSchoolProfile(ctx, platform.SchoolProfileInput{
		Name:          "  SMA Negeri 1  ",
		ShortName:     "SMAN 1",
		LegalName:     "Yayasan SMA Negeri 1",
		NPSN:          "12345678",
		Accreditation: "A",
		Phone:         "0812-3456-789",
		Email:         "Sekolah@Example.COM",
	})
	if err != nil {
		t.Fatal(err)
	}

	if updated.Name != "SMA Negeri 1" {
		t.Fatalf("name = %q, want it trimmed", updated.Name)
	}
	if updated.Email == nil || *updated.Email != "sekolah@example.com" {
		t.Fatalf("email = %v, want it lowercased", updated.Email)
	}

	stored, err := model.Query[platformmodels.School]().WhereEq("id", school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ShortName == nil || *stored.ShortName != "SMAN 1" {
		t.Fatalf("short name = %v, want it stored", stored.ShortName)
	}
	if stored.NPSN == nil || *stored.NPSN != "12345678" {
		t.Fatalf("npsn = %v, want it stored", stored.NPSN)
	}
}

func TestUpdateSchoolProfileClearsOptionalFields(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		short := "SMAN 1"
		phone := "0812"
		school.ShortName = &short
		school.Phone = &phone
	})
	ctx := platform.WithSchool(client.Context(), &school)

	updated, err := platform.UpdateSchoolProfile(ctx, platform.SchoolProfileInput{Name: "SMA Negeri 2"})
	if err != nil {
		t.Fatal(err)
	}

	if updated.ShortName != nil || updated.Phone != nil {
		t.Fatalf("short name = %v, phone = %v, want both cleared", updated.ShortName, updated.Phone)
	}
}

func TestUpdateSchoolProfileValidation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	long := make([]byte, 151)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]platform.SchoolProfileInput{
		"empty name":      {Name: "   "},
		"invalid email":   {Name: "SMA", Email: "bukan-email"},
		"invalid phone":   {Name: "SMA", Phone: "0812-abc"},
		"long name":       {Name: string(long)},
		"long phone":      {Name: "SMA", Phone: "0812345678901234567890"},
		"long short name": {Name: "SMA", ShortName: string(long)},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := platform.UpdateSchoolProfile(ctx, in); !isStatus(err, 422) {
				t.Fatalf("UpdateSchoolProfile() error = %v, want 422", err)
			}
		})
	}
}

func TestUpdateSchoolProfileRequiresTenant(t *testing.T) {
	_, err := platform.UpdateSchoolProfile(context.Background(), platform.SchoolProfileInput{Name: "SMA"})
	if !errors.Is(err, platform.ErrNoTenant) {
		t.Fatalf("UpdateSchoolProfile() error = %v, want ErrNoTenant", err)
	}
}

func TestUpdateSchoolProfileDoesNotTouchOtherSchools(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := platform.UpdateSchoolProfile(ctx, platform.SchoolProfileInput{Name: "SMA Baru"}); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[platformmodels.School]().WhereEq("id", other.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != other.Name {
		t.Fatalf("other school name = %q, want %q", stored.Name, other.Name)
	}
}

func TestUpdateSchoolProfileKeepsIdentity(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	updated, err := platform.UpdateSchoolProfile(ctx, platform.SchoolProfileInput{Name: "Nama Baru"})
	if err != nil {
		t.Fatal(err)
	}

	if updated.Slug != school.Slug || updated.Status != school.Status || updated.SchoolType != school.SchoolType {
		t.Fatalf("identity changed: %+v, want slug/status/type of %+v", updated, school)
	}
}

func TestUpdateSchoolPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionSchoolUpdate)

	allowed, err := auth.Can(ctx, policies.UpdateSchool(&school))
	if err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func TestUpdateSchoolPolicyWithoutPermission(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	user := client.Create(corefactories.User)
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	ctx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)

	allowed, err := auth.Can(ctx, policies.UpdateSchool(&school))
	if err != nil || allowed {
		t.Fatalf("Can() = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestUpdateSchoolPolicyForOtherSchool(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionSchoolUpdate)

	allowed, err := auth.Can(ctx, policies.UpdateSchool(&other))
	if err != nil || allowed {
		t.Fatalf("Can() = (%v, %v), want (false, nil) for another school", allowed, err)
	}
}

// permittedContext gives the context school's member the profile update
// permission.
func permittedContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
	t.Helper()

	user := client.Create(corefactories.User)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	membership.RoleID = &role.ID

	return auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
}
