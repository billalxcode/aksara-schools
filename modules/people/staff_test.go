package people_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	corefactories "app/database/factories"
	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	identityfactories "app/modules/identity/database/factories"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateStaff(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	photo := fileRow(t, ctx)
	department := departmentIn(t, ctx, "Administrasi")

	member, err := people.CreateStaff(ctx, people.StaffInput{
		EmployeeNumber: "S-001",
		Name:           "  Siti Staff  ",
		Gender:         peoplemodels.GenderFemale,
		Email:          "Staff@Example.COM",
		Position:       "  Bendahara  ",
		EmploymentType: peoplemodels.EmploymentContract,
		UserID:         &user.ID,
		PhotoFileID:    &photo.ID,
		DepartmentID:   &department.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if member.Name != "Siti Staff" || member.Position != "Bendahara" {
		t.Fatalf("staff = %+v, want trimmed fields", member)
	}
	if member.Email == nil || *member.Email != "staff@example.com" {
		t.Fatalf("email = %v, want it lowercased", member.Email)
	}
	if member.DepartmentID == nil || *member.DepartmentID != department.ID {
		t.Fatalf("department = %v, want %d", member.DepartmentID, department.ID)
	}
	if member.EmploymentStatus != peoplemodels.EmploymentStatusActive {
		t.Fatalf("status = %q, want active", member.EmploymentStatus)
	}
}

func TestCreateStaffValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara"}
	long := make([]byte, 151)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]func(*people.StaffInput){
		"empty nip":      func(in *people.StaffInput) { in.EmployeeNumber = " " },
		"empty name":     func(in *people.StaffInput) { in.Name = " " },
		"long name":      func(in *people.StaffInput) { in.Name = string(long) },
		"empty position": func(in *people.StaffInput) { in.Position = " " },
		"invalid gender": func(in *people.StaffInput) { in.Gender = "other" },
		"future dob":     func(in *people.StaffInput) { in.DateOfBirth = datePtr(t, "2999-01-01") },
		"invalid email":  func(in *people.StaffInput) { in.Email = "bukan-email" },
		"invalid phone":  func(in *people.StaffInput) { in.Phone = "0812 abc" },
		"invalid type":   func(in *people.StaffInput) { in.EmploymentType = "freelance" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := people.CreateStaff(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestDuplicateStaffNumber(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara"}
	if _, err := people.CreateStaff(ctx, in); err != nil {
		t.Fatal(err)
	}

	in.Name = "Budi"
	if _, err := people.CreateStaff(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate NIP error = %v, want 422", err)
	}
}

func TestStaffRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	userA := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", schoolA).For("user", userA))
	photoA := fileRow(t, ctxA)
	departmentA := departmentIn(t, ctxA, "Administrasi")

	base := people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara"}

	userCase := base
	userCase.UserID = &userA.ID
	if _, err := people.CreateStaff(ctxB, userCase); !isStatus(err, 404) {
		t.Fatalf("user error = %v, want 404", err)
	}

	photoCase := base
	photoCase.PhotoFileID = &photoA.ID
	if _, err := people.CreateStaff(ctxB, photoCase); !isStatus(err, 404) {
		t.Fatalf("photo error = %v, want 404", err)
	}

	departmentCase := base
	departmentCase.DepartmentID = &departmentA.ID
	if _, err := people.CreateStaff(ctxB, departmentCase); !isStatus(err, 404) {
		t.Fatalf("department error = %v, want 404", err)
	}
}

func TestUpdateStaff(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	member, err := people.CreateStaff(ctx, people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.UpdateStaff(ctx, member.ID, people.StaffInput{
		EmployeeNumber: "S-001", Name: "Siti Aminah", Gender: peoplemodels.GenderFemale,
		Position: "Kepala Tata Usaha", EmploymentType: peoplemodels.EmploymentPermanent,
	}); err != nil {
		t.Fatal(err)
	}

	stored, err := people.StaffMember(ctx, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Siti Aminah" || stored.Position != "Kepala Tata Usaha" {
		t.Fatalf("stored = %+v, want the updated fields", stored)
	}
}

func TestStaffIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	member, err := people.CreateStaff(ctxA, people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.StaffMember(ctxB, member.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestStaffFilters(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	department := departmentIn(t, ctx, "Keuangan")

	first, err := people.CreateStaff(ctx, people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara", EmploymentType: peoplemodels.EmploymentPermanent, DepartmentID: &department.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.CreateStaff(ctx, people.StaffInput{EmployeeNumber: "S-002", Name: "Budi", Gender: peoplemodels.GenderMale, Position: "Security", EmploymentType: peoplemodels.EmploymentContract}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SetStaffStatus(ctx, first.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	byType, err := people.Staff(ctx, people.StaffFilter{EmploymentType: peoplemodels.EmploymentContract})
	if err != nil {
		t.Fatal(err)
	}
	if len(byType) != 1 || byType[0].Name != "Budi" {
		t.Fatalf("by type = %+v, want only Budi", byType)
	}

	byDepartment, err := people.Staff(ctx, people.StaffFilter{DepartmentID: &department.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(byDepartment) != 1 || byDepartment[0].ID != first.ID {
		t.Fatalf("by department = %+v, want only Siti", byDepartment)
	}
}

func TestSetStaffStatus(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	member, err := people.CreateStaff(ctx, people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.SetStaffStatus(ctx, member.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SetStaffStatus(ctx, member.ID, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
	if _, err := people.SetStaffStatus(ctx, member.ID, peoplemodels.EmploymentStatusArchived); !isStatus(err, 422) {
		t.Fatalf("archived status error = %v, want 422", err)
	}
}

func TestArchiveStaff(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	member, err := people.CreateStaff(ctx, people.StaffInput{EmployeeNumber: "S-001", Name: "Siti", Gender: peoplemodels.GenderFemale, Position: "Bendahara"})
	if err != nil {
		t.Fatal(err)
	}

	archived, err := people.ArchiveStaff(ctx, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil || archived.EmploymentStatus != peoplemodels.EmploymentStatusArchived {
		t.Fatalf("staff = %+v, want archived", archived)
	}

	if _, err := people.ArchiveStaff(ctx, member.ID); !isStatus(err, 422) {
		t.Fatalf("second archive error = %v, want 422", err)
	}
}

func TestViewStaffPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionStaffView)

	if allowed, err := auth.Can(ctx, policies.ViewStaff(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewStaff(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageStaffPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionStaffManage)

	if allowed, err := auth.Can(ctx, policies.ManageStaff(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func departmentIn(t *testing.T, ctx context.Context, name string) academicsmodels.Department {
	t.Helper()

	department, err := academics.CreateDepartment(ctx, academics.DepartmentInput{Name: name})
	if err != nil {
		t.Fatal(err)
	}

	return *department
}
