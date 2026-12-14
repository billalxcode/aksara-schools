package people_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestEnrollStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	student := studentAt(t, ctx, "2026001")

	enrollment, err := people.EnrollStudent(ctx, student.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}

	if enrollment.AcademicYearID != year.ID || enrollment.ClassID != class.ID {
		t.Fatalf("enrollment = %+v, want the class's year", enrollment)
	}
	if enrollment.Status != peoplemodels.EnrollmentStatusEnrolled || enrollment.EndedOn != nil {
		t.Fatalf("enrollment = %+v, want an active row", enrollment)
	}
	if enrollment.Type != peoplemodels.EnrollmentTypeNew {
		t.Fatalf("type = %q, want the new default", enrollment.Type)
	}
}

func TestEnrollRejectsFullClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 1)
	first := studentAt(t, ctx, "2026001")
	second := studentAt(t, ctx, "2026002")

	if _, err := people.EnrollStudent(ctx, first.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, second.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 when the class is full", err)
	}
}

func TestEnrollRejectsSecondActive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	first := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	second := createClass(t, ctx, year.ID, grade.ID, "B", "7B", 32)
	student := studentAt(t, ctx, "2026001")

	if _, err := people.EnrollStudent(ctx, student.ID, first.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, student.ID, second.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 for a second active enrollment", err)
	}
}

func TestEnrollRejectsOtherSchoolRelations(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	year, grade := classSetup(t, ctxA)
	class := createClass(t, ctxA, year.ID, grade.ID, "A", "7A", 32)
	student := studentAt(t, ctxA, "2026001")

	if _, err := people.EnrollStudent(ctxB, student.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); !isStatus(err, 404) {
		t.Fatalf("other-school student error = %v, want 404", err)
	}

	studentB := studentAt(t, ctxB, "2026002")
	if _, err := people.EnrollStudent(ctxB, studentB.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); !isStatus(err, 404) {
		t.Fatalf("other-school class error = %v, want 404", err)
	}
}

func TestEnrollValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	student := studentAt(t, ctx, "2026001")

	if _, err := people.EnrollStudent(ctx, student.ID, class.ID, people.EnrollmentInput{Type: "exchange"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 for an unknown type", err)
	}
}

func TestTransferClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	source := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	target := createClass(t, ctx, year.ID, grade.ID, "B", "7B", 32)
	student := studentAt(t, ctx, "2026001")

	original, err := people.EnrollStudent(ctx, student.ID, source.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}

	created, err := people.TransferClass(ctx, original.ID, target.ID, parseDate(t, "2026-08-01"))
	if err != nil {
		t.Fatal(err)
	}
	if created.ClassID != target.ID || created.Type != peoplemodels.EnrollmentTypeTransferIn {
		t.Fatalf("created = %+v, want a transfer_in row in the target class", created)
	}

	history, err := people.StudentEnrollments(ctx, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Fatalf("history = %d, want the ended row and the new row", len(history))
	}

	var ended *peoplemodels.Enrollment
	for i := range history {
		if history[i].ID == original.ID {
			ended = &history[i]
		}
	}
	if ended == nil || ended.EndedOn == nil || ended.Status != peoplemodels.EnrollmentStatusTransferredOut {
		t.Fatalf("original = %+v, want it ended and transferred", ended)
	}
}

func TestTransferRejectsOtherYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	source := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	next := nextYear(t, ctx)
	target := createClass(t, ctx, next.ID, grade.ID, "A", "8A", 32)
	student := studentAt(t, ctx, "2026001")

	original, err := people.EnrollStudent(ctx, student.ID, source.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := people.TransferClass(ctx, original.ID, target.ID, parseDate(t, "2027-08-01")); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 for another academic year", err)
	}
}

func TestTransferRejectsFullClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	source := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	target := createClass(t, ctx, year.ID, grade.ID, "B", "7B", 1)
	student := studentAt(t, ctx, "2026001")
	other := studentAt(t, ctx, "2026002")

	original, err := people.EnrollStudent(ctx, student.ID, source.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, other.ID, target.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	if _, err := people.TransferClass(ctx, original.ID, target.ID, parseDate(t, "2026-08-01")); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 when the target is full", err)
	}
}

func TestTransferRejectsInactive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	source := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	target := createClass(t, ctx, year.ID, grade.ID, "B", "7B", 32)
	student := studentAt(t, ctx, "2026001")

	original, err := people.EnrollStudent(ctx, student.ID, source.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.WithdrawStudent(ctx, original.ID, parseDate(t, "2026-08-01")); err != nil {
		t.Fatal(err)
	}

	if _, err := people.TransferClass(ctx, original.ID, target.ID, parseDate(t, "2026-09-01")); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 for an inactive enrollment", err)
	}
}

func TestWithdrawStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	student := studentAt(t, ctx, "2026001")

	enrollment, err := people.EnrollStudent(ctx, student.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}

	withdrawn, err := people.WithdrawStudent(ctx, enrollment.ID, parseDate(t, "2026-09-01"))
	if err != nil {
		t.Fatal(err)
	}
	if withdrawn.EndedOn == nil || withdrawn.Status != peoplemodels.EnrollmentStatusWithdrawn {
		t.Fatalf("enrollment = %+v, want withdrawn with an end date", withdrawn)
	}

	if _, err := people.WithdrawStudent(ctx, enrollment.ID, parseDate(t, "2026-10-01")); !isStatus(err, 422) {
		t.Fatalf("second withdraw error = %v, want 422", err)
	}
}

func TestEnrollmentsListsActiveClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)

	first := studentAt(t, ctx, "2026001")
	second := studentAt(t, ctx, "2026002")
	firstRow, err := people.EnrollStudent(ctx, first.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, second.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.WithdrawStudent(ctx, firstRow.ID, parseDate(t, "2026-09-01")); err != nil {
		t.Fatal(err)
	}

	rows, err := people.Enrollments(ctx, class.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].StudentID != second.ID {
		t.Fatalf("rows = %+v, want only the active student", rows)
	}
}

func TestManageEnrollmentsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionEnrollmentsManage)

	if allowed, err := auth.Can(ctx, policies.ManageEnrollments(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageEnrollments(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func classSetup(t *testing.T, ctx context.Context) (academicsmodels.AcademicYear, academicsmodels.GradeLevel) {
	t.Helper()

	return academicYearRow(t, ctx), gradeRow(t, ctx)
}

func createClass(t *testing.T, ctx context.Context, yearID, gradeID int64, section, code string, capacity int) academicsmodels.Class {
	t.Helper()

	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: yearID,
		GradeLevelID:   gradeID,
		Section:        section,
		Code:           code,
		Capacity:       capacity,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *class
}

func nextYear(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2027/2028", StartsOn: parseDate(t, "2027-07-01"), EndsOn: parseDate(t, "2028-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}

func studentAt(t *testing.T, ctx context.Context, nis string) peoplemodels.Student {
	t.Helper()

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS:         nis,
		Name:        "Siswa " + nis,
		Gender:      peoplemodels.GenderMale,
		DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *student
}

func TestEnrollmentSyncsStudentClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	first := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	second := createClass(t, ctx, year.ID, grade.ID, "B", "7B", 32)
	student := studentAt(t, ctx, "2026001")

	enrollment, err := people.EnrollStudent(ctx, student.ID, first.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")})
	if err != nil {
		t.Fatal(err)
	}
	if stored := studentRowOf(t, ctx, student.ID); stored.ClassID == nil || *stored.ClassID != first.ID {
		t.Fatalf("class = %v, want %d after enrolling", stored.ClassID, first.ID)
	}

	transferred, err := people.TransferClass(ctx, enrollment.ID, second.ID, parseDate(t, "2026-08-01"))
	if err != nil {
		t.Fatal(err)
	}
	if stored := studentRowOf(t, ctx, student.ID); stored.ClassID == nil || *stored.ClassID != second.ID {
		t.Fatalf("class = %v, want %d after transfer", stored.ClassID, second.ID)
	}

	if _, err := people.WithdrawStudent(ctx, transferred.ID, parseDate(t, "2026-09-01")); err != nil {
		t.Fatal(err)
	}
	if stored := studentRowOf(t, ctx, student.ID); stored.ClassID != nil {
		t.Fatalf("class = %v, want nil after withdrawal", stored.ClassID)
	}
}

func studentRowOf(t *testing.T, ctx context.Context, id int64) peoplemodels.Student {
	t.Helper()

	row, err := model.Query[peoplemodels.Student]().WhereEq("id", id).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return row
}
