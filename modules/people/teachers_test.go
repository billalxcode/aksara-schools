package people_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"

	corefactories "app/database/factories"
	identityfactories "app/modules/identity/database/factories"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateTeacher(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	photo := fileRow(t, ctx)

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: "198001",
		NUPTK:          "1234567890",
		Name:           "  Budi Guru  ",
		Gender:         peoplemodels.GenderMale,
		DateOfBirth:    datePtr(t, "1980-01-01"),
		Email:          "Guru@Example.COM",
		Phone:          "0812-3456",
		EmploymentType: peoplemodels.EmploymentContract,
		UserID:         &user.ID,
		PhotoFileID:    &photo.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if teacher.Name != "Budi Guru" || teacher.EmployeeNumber != "198001" {
		t.Fatalf("teacher = %+v, want the trimmed name and NIP", teacher)
	}
	if teacher.Email == nil || *teacher.Email != "guru@example.com" {
		t.Fatalf("email = %v, want it lowercased", teacher.Email)
	}
	if teacher.UserID == nil || *teacher.UserID != user.ID {
		t.Fatalf("user = %v, want %d", teacher.UserID, user.ID)
	}
	if teacher.PhotoFileID == nil || *teacher.PhotoFileID != photo.ID {
		t.Fatalf("photo = %v, want %d", teacher.PhotoFileID, photo.ID)
	}
	if teacher.EmploymentStatus != peoplemodels.EmploymentStatusActive {
		t.Fatalf("status = %q, want active", teacher.EmploymentStatus)
	}
}

func TestCreateTeacherValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := people.TeacherInput{EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale}
	long := make([]byte, 151)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]func(*people.TeacherInput){
		"empty nip":        func(in *people.TeacherInput) { in.EmployeeNumber = " " },
		"invalid nuptk":    func(in *people.TeacherInput) { in.NUPTK = "12 34" },
		"empty name":       func(in *people.TeacherInput) { in.Name = " " },
		"long name":        func(in *people.TeacherInput) { in.Name = string(long) },
		"invalid gender":   func(in *people.TeacherInput) { in.Gender = "other" },
		"future dob":       func(in *people.TeacherInput) { in.DateOfBirth = datePtr(t, "2999-01-01") },
		"invalid email":    func(in *people.TeacherInput) { in.Email = "bukan-email" },
		"invalid phone":    func(in *people.TeacherInput) { in.Phone = "0812 abc" },
		"invalid type":     func(in *people.TeacherInput) { in.EmploymentType = "freelance" },
		"empty employment": func(in *people.TeacherInput) { in.EmploymentType = "" },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			// Empty employment is valid (it defaults), so only check the rest.
			if name == "empty employment" {
				if _, err := people.CreateTeacher(ctx, in); err != nil {
					t.Fatalf("empty employment = %v, want the default", err)
				}

				return
			}

			if _, err := people.CreateTeacher(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestDuplicateEmployeeNumber(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := people.TeacherInput{EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale}
	if _, err := people.CreateTeacher(ctx, in); err != nil {
		t.Fatal(err)
	}

	in.Name = "Siti"
	if _, err := people.CreateTeacher(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate NIP error = %v, want 422", err)
	}
}

func TestDuplicateNUPTK(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	first := people.TeacherInput{EmployeeNumber: "198001", NUPTK: "1234567890", Name: "Budi", Gender: peoplemodels.GenderMale}
	if _, err := people.CreateTeacher(ctx, first); err != nil {
		t.Fatal(err)
	}

	second := first
	second.EmployeeNumber = "198002"
	second.Name = "Siti"
	if _, err := people.CreateTeacher(ctx, second); !isStatus(err, 422) {
		t.Fatalf("duplicate NUPTK error = %v, want 422", err)
	}

	third := second
	third.NUPTK = ""
	third.EmployeeNumber = "198003"
	if _, err := people.CreateTeacher(ctx, third); err != nil {
		t.Fatalf("a second empty NUPTK = %v, want it allowed", err)
	}
}

func TestTeacherUserIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	user := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", schoolA).For("user", user))

	_, err := people.CreateTeacher(ctxB, people.TeacherInput{
		EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale, UserID: &user.ID,
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestTeacherPhotoIsSchoolScoped(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	photo := fileRow(t, ctxA)

	_, err := people.CreateTeacher(ctxB, people.TeacherInput{
		EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale, PhotoFileID: &photo.ID,
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestUpdateTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := people.UpdateTeacher(ctx, teacher.ID, people.TeacherInput{
		EmployeeNumber: "198001", Name: "Budi Santoso", Gender: peoplemodels.GenderMale, EmploymentType: peoplemodels.EmploymentContract,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Budi Santoso" {
		t.Fatalf("name = %q, want Budi Santoso", updated.Name)
	}

	stored, err := people.Teacher(ctx, teacher.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Budi Santoso" || stored.EmploymentType != peoplemodels.EmploymentContract {
		t.Fatalf("stored = %+v, want the updated fields", stored)
	}
}

func TestTeacherIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	teacher, err := people.CreateTeacher(ctxA, people.TeacherInput{EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.Teacher(ctxB, teacher.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestTeachersFilters(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	first, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale, EmploymentType: peoplemodels.EmploymentPermanent})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "198002", Name: "Siti", Gender: peoplemodels.GenderFemale, EmploymentType: peoplemodels.EmploymentContract}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SetTeacherStatus(ctx, first.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	byType, err := people.Teachers(ctx, people.TeacherFilter{EmploymentType: peoplemodels.EmploymentContract})
	if err != nil {
		t.Fatal(err)
	}
	if len(byType) != 1 || byType[0].Name != "Siti" {
		t.Fatalf("by type = %+v, want only Siti", byType)
	}

	byStatus, err := people.Teachers(ctx, people.TeacherFilter{EmploymentStatus: peoplemodels.EmploymentStatusOnLeave})
	if err != nil {
		t.Fatal(err)
	}
	if len(byStatus) != 1 || byStatus[0].ID != first.ID {
		t.Fatalf("by status = %+v, want only Budi", byStatus)
	}
}

func TestSetTeacherStatus(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.SetTeacherStatus(ctx, teacher.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SetTeacherStatus(ctx, teacher.ID, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
	if _, err := people.SetTeacherStatus(ctx, teacher.ID, peoplemodels.EmploymentStatusArchived); !isStatus(err, 422) {
		t.Fatalf("archived status error = %v, want 422", err)
	}
}

func TestArchiveTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "198001", Name: "Budi", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}

	archived, err := people.ArchiveTeacher(ctx, teacher.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil || archived.EmploymentStatus != peoplemodels.EmploymentStatusArchived {
		t.Fatalf("teacher = %+v, want archived", archived)
	}

	if _, err := people.ArchiveTeacher(ctx, teacher.ID); !isStatus(err, 422) {
		t.Fatalf("second archive error = %v, want 422", err)
	}
}

func TestViewTeachersPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionTeachersView)

	if allowed, err := auth.Can(ctx, policies.ViewTeachers(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewTeachers(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageTeachersPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionTeachersManage)

	if allowed, err := auth.Can(ctx, policies.ManageTeachers(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func datePtr(t *testing.T, value string) *date.Date {
	t.Helper()

	parsed := parseDate(t, value)

	return &parsed
}
