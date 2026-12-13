package people_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/documents"
	documentsmodels "app/modules/documents/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateStudent(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	class := classRow(t, ctx)
	photo := fileRow(t, ctx)

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS:           "2026001",
		NISN:          "1234567890",
		Name:          "  Budi Santoso  ",
		PreferredName: "Budi",
		Gender:        peoplemodels.GenderMale,
		DateOfBirth:   parseDate(t, "2012-05-01"),
		ClassID:       &class.ID,
		PhotoFileID:   &photo.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if student.Name != "Budi Santoso" || student.NIS != "2026001" {
		t.Fatalf("student = %+v, want the trimmed name and NIS", student)
	}
	if student.NISN == nil || *student.NISN != "1234567890" {
		t.Fatalf("nisn = %v, want 1234567890", student.NISN)
	}
	if student.ClassID == nil || *student.ClassID != class.ID {
		t.Fatalf("class = %v, want %d", student.ClassID, class.ID)
	}
	if student.PhotoFileID == nil || *student.PhotoFileID != photo.ID {
		t.Fatalf("photo = %v, want %d", student.PhotoFileID, photo.ID)
	}
	if student.Status != peoplemodels.StudentStatusActive || student.ArchivedAt != nil {
		t.Fatalf("student = %+v, want an active, unarchived record", student)
	}
}

func TestCreateStudentValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := people.StudentInput{
		NIS:         "2026001",
		Name:        "Budi",
		Gender:      peoplemodels.GenderMale,
		DateOfBirth: parseDate(t, "2012-05-01"),
	}
	long := make([]byte, 151)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]func(*people.StudentInput){
		"invalid nis":    func(in *people.StudentInput) { in.NIS = "2026 001" },
		"invalid nisn":   func(in *people.StudentInput) { in.NISN = "12A" },
		"empty name":     func(in *people.StudentInput) { in.Name = " " },
		"long name":      func(in *people.StudentInput) { in.Name = string(long) },
		"invalid gender": func(in *people.StudentInput) { in.Gender = "other" },
		"zero dob":       func(in *people.StudentInput) { in.DateOfBirth = date.Date{} },
		"future dob":     func(in *people.StudentInput) { in.DateOfBirth = parseDate(t, "2999-01-01") },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := people.CreateStudent(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestDuplicateNIS(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := people.StudentInput{NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01")}
	if _, err := people.CreateStudent(ctx, in); err != nil {
		t.Fatal(err)
	}

	in.Name = "Siti"
	if _, err := people.CreateStudent(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate NIS error = %v, want 422", err)
	}
}

func TestDuplicateNISN(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	first := people.StudentInput{NIS: "2026001", NISN: "1234567890", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01")}
	if _, err := people.CreateStudent(ctx, first); err != nil {
		t.Fatal(err)
	}

	second := first
	second.NIS = "2026002"
	second.Name = "Siti"
	if _, err := people.CreateStudent(ctx, second); !isStatus(err, 422) {
		t.Fatalf("duplicate NISN error = %v, want 422", err)
	}

	third := second
	third.NISN = ""
	third.NIS = "2026003"
	if _, err := people.CreateStudent(ctx, third); err != nil {
		t.Fatalf("a second empty NISN = %v, want it allowed", err)
	}
}

func TestClassIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	class := classRow(t, ctxA)

	_, err := people.CreateStudent(ctxB, people.StudentInput{
		NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"), ClassID: &class.ID,
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestPhotoIsSchoolScoped(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	photo := fileRow(t, ctxA)

	_, err := people.CreateStudent(ctxB, people.StudentInput{
		NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"), PhotoFileID: &photo.ID,
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestUpdateStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := people.UpdateStudent(ctx, student.ID, people.StudentInput{
		NIS: "2026001", Name: "Budi Santoso", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Budi Santoso" {
		t.Fatalf("name = %q, want Budi Santoso", updated.Name)
	}

	stored, err := people.Student(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Budi Santoso" || stored.Status != peoplemodels.StudentStatusActive {
		t.Fatalf("stored = %+v, want the new name and unchanged status", stored)
	}
}

func TestStudentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	student, err := people.CreateStudent(ctxA, people.StudentInput{NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.Student(ctxB, student.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestStudentsFilters(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	class := classRow(t, ctx)

	inClass, err := people.CreateStudent(ctx, people.StudentInput{NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"), ClassID: &class.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.CreateStudent(ctx, people.StudentInput{NIS: "2026002", Name: "Siti", Gender: peoplemodels.GenderFemale, DateOfBirth: parseDate(t, "2012-06-01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SetStudentStatus(ctx, inClass.ID, peoplemodels.StudentStatusSuspended); err != nil {
		t.Fatal(err)
	}

	byClass, err := people.Students(ctx, people.StudentFilter{ClassID: &class.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(byClass) != 1 || byClass[0].ID != inClass.ID {
		t.Fatalf("by class = %+v, want only the class member", byClass)
	}

	byStatus, err := people.Students(ctx, people.StudentFilter{Status: peoplemodels.StudentStatusActive})
	if err != nil {
		t.Fatal(err)
	}
	if len(byStatus) != 1 || byStatus[0].NIS != "2026002" {
		t.Fatalf("by status = %+v, want only the active student", byStatus)
	}
}

func TestSetStudentStatus(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	student, err := people.CreateStudent(ctx, people.StudentInput{NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.SetStudentStatus(ctx, student.ID, peoplemodels.StudentStatusSuspended); err != nil {
		t.Fatal(err)
	}
	if _, err := people.SetStudentStatus(ctx, student.ID, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
	if _, err := people.SetStudentStatus(ctx, student.ID, peoplemodels.StudentStatusArchived); !isStatus(err, 422) {
		t.Fatalf("archived status error = %v, want 422", err)
	}
}

func TestArchiveStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	student, err := people.CreateStudent(ctx, people.StudentInput{NIS: "2026001", Name: "Budi", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}

	archived, err := people.ArchiveStudent(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil || archived.Status != peoplemodels.StudentStatusArchived {
		t.Fatalf("student = %+v, want archived", archived)
	}

	if _, err := people.ArchiveStudent(ctx, student.ID); !isStatus(err, 422) {
		t.Fatalf("second archive error = %v, want 422", err)
	}
}

func TestViewStudentsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionStudentsView)

	if allowed, err := auth.Can(ctx, policies.ViewStudents(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewStudents(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageStudentsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionStudentsManage)

	if allowed, err := auth.Can(ctx, policies.ManageStudents(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func classRow(t *testing.T, ctx context.Context) academicsmodels.Class {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2026/2027", StartsOn: parseDate(t, "2026-07-01"), EndsOn: parseDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}
	grade, err := academics.CreateGradeLevel(ctx, academics.GradeLevelInput{Code: "7", Name: "Kelas 7"})
	if err != nil {
		t.Fatal(err)
	}
	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Code: "7A", Capacity: 32,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *class
}

func fileRow(t *testing.T, ctx context.Context) documentsmodels.File {
	t.Helper()

	file, err := documents.StoreFile(ctx, documents.FileInput{
		OriginalName: "foto.png", MimeType: "image/png", Content: []byte("foto"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *file
}

func parseDate(t *testing.T, value string) date.Date {
	t.Helper()

	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func permissionContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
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

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
