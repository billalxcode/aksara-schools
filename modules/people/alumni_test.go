package people_test

import (
	"testing"

	"go.laravel.com/auth"

	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateAlumnusFromStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")
	year := academicYearRow(t, ctx)

	if _, err := people.SetStudentStatus(ctx, student.ID, peoplemodels.StudentStatusGraduated); err != nil {
		t.Fatal(err)
	}

	alumnus, err := people.CreateAlumnus(ctx, people.AlumniInput{
		StudentID:        &student.ID,
		GraduationYearID: &year.ID,
		GraduatedOn:      datePtr(t, "2026-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if alumnus.Name != student.Name {
		t.Fatalf("name = %q, want the student's %q", alumnus.Name, student.Name)
	}
	if alumnus.GraduationYearID == nil || *alumnus.GraduationYearID != year.ID {
		t.Fatalf("graduation year = %v, want %d", alumnus.GraduationYearID, year.ID)
	}
}

func TestCreateAlumnusWithoutStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	alumnus, err := people.CreateAlumnus(ctx, people.AlumniInput{Name: "  Alumni Lama  ", NISN: "1234567890"})
	if err != nil {
		t.Fatal(err)
	}
	if alumnus.Name != "Alumni Lama" || alumnus.StudentID != nil {
		t.Fatalf("alumnus = %+v, want an imported name without a student", alumnus)
	}
}

func TestAlumnusRequiresGraduatedStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")

	_, err := people.CreateAlumnus(ctx, people.AlumniInput{StudentID: &student.ID})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAlumnusValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []people.AlumniInput{
		{Name: " "},
		{Name: "Alumni", NISN: "12A"},
		{Name: "Alumni", Email: "bukan-email"},
		{Name: "Alumni", Phone: "0812 abc"},
		{Name: "Alumni", GraduatedOn: datePtr(t, "2999-01-01")},
	}
	for _, in := range cases {
		if _, err := people.CreateAlumnus(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateAlumnus(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestAlumnusDuplicateStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	student := studentAt(t, ctx, "2026001")

	if _, err := people.SetStudentStatus(ctx, student.ID, peoplemodels.StudentStatusGraduated); err != nil {
		t.Fatal(err)
	}

	in := people.AlumniInput{StudentID: &student.ID}
	if _, err := people.CreateAlumnus(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := people.CreateAlumnus(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestGraduationYearIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	yearA := academicYearRow(t, ctxA)

	_, err := people.CreateAlumnus(ctxB, people.AlumniInput{Name: "Alumni", GraduationYearID: &yearA.ID})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestAlumniFilterYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := academicYearRow(t, ctx)
	second := nextYear(t, ctx)

	if _, err := people.CreateAlumnus(ctx, people.AlumniInput{Name: "Satu", GraduationYearID: &first.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.CreateAlumnus(ctx, people.AlumniInput{Name: "Dua", GraduationYearID: &second.ID}); err != nil {
		t.Fatal(err)
	}

	rows, err := people.Alumni(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Name != "Satu" {
		t.Fatalf("rows = %+v, want only the first year", rows)
	}
}

func TestUpdateAlumniContact(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	alumnus, err := people.CreateAlumnus(ctx, people.AlumniInput{Name: "Alumni"})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := people.UpdateAlumniContact(ctx, alumnus.ID, "Alumni@Example.COM", "0812-3456")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Email == nil || *updated.Email != "alumni@example.com" {
		t.Fatalf("email = %v, want it lowercased", updated.Email)
	}

	if _, err := people.UpdateAlumniContact(ctx, alumnus.ID, "bukan-email", ""); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestArchiveAlumnus(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	alumnus, err := people.CreateAlumnus(ctx, people.AlumniInput{Name: "Alumni"})
	if err != nil {
		t.Fatal(err)
	}

	archived, err := people.ArchiveAlumnus(ctx, alumnus.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.Status != peoplemodels.AlumniArchived {
		t.Fatalf("status = %q, want archived", archived.Status)
	}

	if _, err := people.ArchiveAlumnus(ctx, alumnus.ID); !isStatus(err, 422) {
		t.Fatalf("second archive error = %v, want 422", err)
	}
}

func TestAlumniIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	alumnus, err := people.CreateAlumnus(ctxA, people.AlumniInput{Name: "Alumni"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.Alumnus(ctxB, alumnus.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestViewAlumniPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionAlumniView)

	if allowed, err := auth.Can(ctx, policies.ViewAlumni(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewAlumni(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageAlumniPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionAlumniManage)

	if allowed, err := auth.Can(ctx, policies.ManageAlumni(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}
