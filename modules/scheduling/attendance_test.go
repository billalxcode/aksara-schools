package scheduling_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
	"app/policies"
	testkit "app/tests"
)

func TestRecordDailyAttendance(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	student := enrolledStudent(t, ctx, class, "2026001")

	record, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{
		StudentID: student.ID,
		ClassID:   class.ID,
		Date:      parseDate(t, "2026-08-01"),
		Status:    schedmodels.AttendancePresent,
	})
	if err != nil {
		t.Fatal(err)
	}

	if record.AcademicYearID != year.ID || record.PeriodID != nil {
		t.Fatalf("record = %+v, want the class's year and a daily mark", record)
	}
}

func TestRecordPeriodAttendance(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	student := enrolledStudent(t, ctx, class, "2026001")
	period := periodRow(t, ctx, 1)
	day := parseDate(t, "2026-08-01")

	if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: day, Status: schedmodels.AttendancePresent}); err != nil {
		t.Fatal(err)
	}
	record, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: day, PeriodID: &period.ID, Status: schedmodels.AttendanceAbsent})
	if err != nil {
		t.Fatal(err)
	}
	if record.PeriodID == nil || *record.PeriodID != period.ID {
		t.Fatalf("record = %+v, want the period mark", record)
	}

	count, err := model.Query[schedmodels.AttendanceRecord]().WhereEq("student_id", student.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("rows = %d, want a daily and a period row", count)
	}
}

func TestRecordAttendanceUpserts(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	student := enrolledStudent(t, ctx, class, "2026001")
	day := parseDate(t, "2026-08-01")

	if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: day, Status: schedmodels.AttendancePresent}); err != nil {
		t.Fatal(err)
	}
	updated, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: day, Status: schedmodels.AttendanceLate, Note: "Terlambat 10 menit"})
	if err != nil {
		t.Fatal(err)
	}

	if updated.Status != schedmodels.AttendanceLate || updated.Note == nil {
		t.Fatalf("record = %+v, want the late status and note", updated)
	}

	count, err := model.Query[schedmodels.AttendanceRecord]().WhereEq("student_id", student.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want the same row updated", count)
	}
}

func TestRecordRejectsNonEnrolledStudent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	student := studentIn(t, ctx, "2026001")

	_, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: parseDate(t, "2026-08-01"), Status: schedmodels.AttendancePresent})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestRecordValidatesStatus(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	student := enrolledStudent(t, ctx, class, "2026001")

	if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: parseDate(t, "2026-08-01"), Status: "unknown"}); !isStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
}

func TestRecordRejectsOtherSchoolRelations(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	year := yearRow(t, ctxA)
	grade := gradeRow(t, ctxA)
	class := classIn(t, ctxA, year.ID, grade.ID, "A", "7A")
	student := enrolledStudent(t, ctxA, class, "2026001")

	_, err := scheduling.RecordAttendance(ctxB, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: parseDate(t, "2026-08-01"), Status: schedmodels.AttendancePresent})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404 for another school's student", err)
	}
}

func TestClassAttendanceFiltersDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	first := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	second := classIn(t, ctx, year.ID, grade.ID, "B", "7B")
	student := enrolledStudent(t, ctx, first, "2026001")
	other := enrolledStudent(t, ctx, second, "2026002")

	for _, day := range []string{"2026-08-01", "2026-08-02"} {
		if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: first.ID, Date: parseDate(t, day), Status: schedmodels.AttendancePresent}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: other.ID, ClassID: second.ID, Date: parseDate(t, "2026-08-01"), Status: schedmodels.AttendancePresent}); err != nil {
		t.Fatal(err)
	}

	rows, err := scheduling.ClassAttendance(ctx, first.ID, parseDate(t, "2026-08-01"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].StudentID != student.ID {
		t.Fatalf("rows = %+v, want only the first class on that date", rows)
	}
}

func TestStudentAttendanceRange(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	student := enrolledStudent(t, ctx, class, "2026001")

	for _, day := range []string{"2026-08-01", "2026-08-05", "2026-09-01"} {
		if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: parseDate(t, day), Status: schedmodels.AttendancePresent}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := scheduling.StudentAttendance(ctx, student.ID, parseDate(t, "2026-08-01"), parseDate(t, "2026-08-31"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want the two August marks", len(rows))
	}

	if _, err := scheduling.StudentAttendance(ctx, student.ID, parseDate(t, "2026-09-01"), parseDate(t, "2026-08-01")); !isStatus(err, 422) {
		t.Fatalf("inverted range error = %v, want 422", err)
	}
}

func TestAttendanceSummary(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	student := enrolledStudent(t, ctx, class, "2026001")

	for day, status := range map[string]schedmodels.AttendanceStatus{
		"2026-08-01": schedmodels.AttendancePresent,
		"2026-08-02": schedmodels.AttendanceAbsent,
		"2026-08-03": schedmodels.AttendanceAbsent,
	} {
		if _, err := scheduling.RecordAttendance(ctx, scheduling.AttendanceInput{StudentID: student.ID, ClassID: class.ID, Date: parseDate(t, day), Status: status}); err != nil {
			t.Fatal(err)
		}
	}

	summary, err := scheduling.AttendanceSummaryOf(ctx, student.ID, parseDate(t, "2026-08-01"), parseDate(t, "2026-08-31"))
	if err != nil {
		t.Fatal(err)
	}
	if summary[schedmodels.AttendancePresent] != 1 || summary[schedmodels.AttendanceAbsent] != 2 {
		t.Fatalf("summary = %+v, want one present and two absent", summary)
	}
}

func TestManageAttendancePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, scheduling.PermissionAttendanceManage)

	if allowed, err := auth.Can(ctx, policies.ManageAttendance(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageAttendance(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func studentIn(t *testing.T, ctx context.Context, nis string) peoplemodels.Student {
	t.Helper()

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: nis, Name: "Siswa " + nis, Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *student
}

func enrolledStudent(t *testing.T, ctx context.Context, class academicsmodels.Class, nis string) peoplemodels.Student {
	t.Helper()

	student := studentIn(t, ctx, nis)
	if _, err := people.EnrollStudent(ctx, student.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	return student
}
