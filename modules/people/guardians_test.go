package people_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	identityfactories "app/modules/identity/database/factories"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateGuardian(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	guardian, err := people.CreateGuardian(ctx, people.GuardianInput{
		Name:         "  Budi Santoso  ",
		Relationship: peoplemodels.GuardianFather,
		Email:        "Budi@Example.COM",
		Phone:        "0812-3456",
	})
	if err != nil {
		t.Fatal(err)
	}

	if guardian.Name != "Budi Santoso" || guardian.Relationship != peoplemodels.GuardianFather {
		t.Fatalf("guardian = %+v, want the trimmed name and relationship", guardian)
	}
	if guardian.Email == nil || *guardian.Email != "budi@example.com" {
		t.Fatalf("email = %v, want it lowercased", guardian.Email)
	}

	rows, err := people.Guardians(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("guardians = %d, want 1", len(rows))
	}
}

func TestCreateGuardianValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := people.GuardianInput{Name: "Budi", Relationship: peoplemodels.GuardianFather}
	cases := map[string]func(*people.GuardianInput){
		"empty name":           func(in *people.GuardianInput) { in.Name = " " },
		"invalid relationship": func(in *people.GuardianInput) { in.Relationship = "uncle" },
		"invalid email":        func(in *people.GuardianInput) { in.Email = "bukan-email" },
		"invalid phone":        func(in *people.GuardianInput) { in.Phone = "0812 abc" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := people.CreateGuardian(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestGuardianUserIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	if _, err := people.CreateGuardian(ctx, people.GuardianInput{Name: "Budi", Relationship: peoplemodels.GuardianFather, UserID: &user.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404 without a membership", err)
	}

	client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	if _, err := people.CreateGuardian(ctx, people.GuardianInput{Name: "Budi", Relationship: peoplemodels.GuardianFather, UserID: &user.ID}); err != nil {
		t.Fatalf("with a membership: %v", err)
	}
}

func TestGuardiansAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	guardianAt(t, ctxA, "Budi")

	rows, err := people.Guardians(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", rows)
	}
}

func TestUpdateGuardian(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	guardian := guardianAt(t, ctx, "Budi")

	updated, err := people.UpdateGuardian(ctx, guardian.ID, people.GuardianInput{
		Name: "Budi Santoso", Relationship: peoplemodels.GuardianMother, Email: "siti@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Budi Santoso" {
		t.Fatalf("name = %q, want Budi Santoso", updated.Name)
	}

	stored, err := model.Query[peoplemodels.Guardian]().WhereEq("id", guardian.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Relationship != peoplemodels.GuardianMother || stored.Email == nil || *stored.Email != "siti@example.com" {
		t.Fatalf("stored = %+v, want the updated fields", stored)
	}
}

func TestLinkGuardian(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	guardian := guardianAt(t, ctx, "Budi")

	link, err := people.LinkGuardian(ctx, student.ID, guardian.ID, people.GuardianLinkInput{
		IsPrimary: true, IsEmergency: true, ReceivesBilling: true, CanPickup: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !link.IsPrimary || !link.CanPickup {
		t.Fatalf("link = %+v, want the stored roles", link)
	}

	links, err := people.GuardiansOf(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].Guardian == nil || links[0].Guardian.Name != "Budi" {
		t.Fatalf("links = %+v, want the loaded guardian", links)
	}
}

func TestLinkRejectsOtherSchoolRelations(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	studentA := studentAt(t, ctxA, "2026001")
	guardianA := guardianAt(t, ctxA, "Budi")
	studentB := studentAt(t, ctxB, "2026002")

	if _, err := people.LinkGuardian(ctxB, studentB.ID, guardianA.ID, people.GuardianLinkInput{}); !isStatus(err, 404) {
		t.Fatalf("other-school guardian error = %v, want 404", err)
	}
	if _, err := people.LinkGuardian(ctxB, studentA.ID, guardianA.ID, people.GuardianLinkInput{}); !isStatus(err, 404) {
		t.Fatalf("other-school student error = %v, want 404", err)
	}
}

func TestLinkDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	guardian := guardianAt(t, ctx, "Budi")

	if _, err := people.LinkGuardian(ctx, student.ID, guardian.ID, people.GuardianLinkInput{}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.LinkGuardian(ctx, student.ID, guardian.ID, people.GuardianLinkInput{}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPrimaryGuardianIsUnique(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	first := guardianAt(t, ctx, "Budi")
	second := guardianAt(t, ctx, "Siti")

	if _, err := people.LinkGuardian(ctx, student.ID, first.ID, people.GuardianLinkInput{IsPrimary: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.LinkGuardian(ctx, student.ID, second.ID, people.GuardianLinkInput{IsPrimary: true}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestUnlinkGuardian(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	guardian := guardianAt(t, ctx, "Budi")

	if _, err := people.LinkGuardian(ctx, student.ID, guardian.ID, people.GuardianLinkInput{}); err != nil {
		t.Fatal(err)
	}
	if err := people.UnlinkGuardian(ctx, student.ID, guardian.ID); err != nil {
		t.Fatal(err)
	}

	links, err := people.GuardiansOf(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Fatalf("links = %+v, want none", links)
	}

	if err := people.UnlinkGuardian(ctx, student.ID, guardian.ID); !isStatus(err, 404) {
		t.Fatalf("second unlink error = %v, want 404", err)
	}
}

func TestGuardiansOfIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	student := studentAt(t, ctxA, "2026001")

	if _, err := people.GuardiansOf(ctxB, student.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestViewGuardiansPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionGuardiansView)

	if allowed, err := auth.Can(ctx, policies.ViewGuardians(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewGuardians(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageGuardiansPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionGuardiansManage)

	if allowed, err := auth.Can(ctx, policies.ManageGuardians(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func guardianAt(t *testing.T, ctx context.Context, name string) peoplemodels.Guardian {
	t.Helper()

	guardian, err := people.CreateGuardian(ctx, people.GuardianInput{Name: name, Relationship: peoplemodels.GuardianFather})
	if err != nil {
		t.Fatal(err)
	}

	return *guardian
}
