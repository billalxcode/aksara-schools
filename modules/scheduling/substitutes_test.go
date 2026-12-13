package scheduling_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

func TestAssignSubstitute(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)
	substitute := teacherIn(t, ctx, "198002")

	assignment, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{
		ScheduleID:          entry.ID,
		SubstituteTeacherID: substitute.ID,
		Date:                parseDate(t, "2026-07-20"),
		Reason:              "Sakit",
	})
	if err != nil {
		t.Fatal(err)
	}

	if assignment.OriginalTeacherID != entry.TeacherID {
		t.Fatalf("original teacher = %d, want the slot's %d", assignment.OriginalTeacherID, entry.TeacherID)
	}
	if assignment.SubstituteTeacherID != substitute.ID || assignment.Status != schedmodels.SubstituteStatusAssigned {
		t.Fatalf("assignment = %+v, want the substitute assigned", assignment)
	}
}

func TestAssignRejectsSameTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)

	_, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{
		ScheduleID: entry.ID, SubstituteTeacherID: entry.TeacherID, Date: parseDate(t, "2026-07-20"), Reason: "Sakit",
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssignRejectsInactiveTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)
	substitute := teacherIn(t, ctx, "198002")

	if _, err := people.SetTeacherStatus(ctx, substitute.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	_, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{
		ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Date: parseDate(t, "2026-07-20"), Reason: "Sakit",
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssignRejectsConflictingSchedule(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)

	class, err := model.Query[academicsmodels.Class]().WhereEq("id", entry.ClassID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	otherClass := classIn(t, ctx, class.AcademicYearID, class.GradeLevelID, "B", "7B")
	substitute := teacherIn(t, ctx, "198002")
	subject, err := model.Query[academicsmodels.Subject]().WhereEq("id", entry.SubjectID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{
		ClassID: otherClass.ID, SubjectID: subject.ID, TeacherID: substitute.ID, PeriodID: entry.PeriodID, DayOfWeek: entry.DayOfWeek,
	}); err != nil {
		t.Fatal(err)
	}

	_, err = scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{
		ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Date: parseDate(t, "2026-07-20"), Reason: "Sakit",
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422 when the substitute already teaches in that slot", err)
	}
}

func TestAssignRejectsDuplicateSlot(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)
	first := teacherIn(t, ctx, "198002")
	second := teacherIn(t, ctx, "198003")
	day := parseDate(t, "2026-07-20")

	if _, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: first.ID, Date: day, Reason: "Sakit"}); err != nil {
		t.Fatal(err)
	}

	_, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: second.ID, Date: day, Reason: "Sakit"})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssignRejectsOtherSchoolRelations(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	entryA := scheduleEntry(t, ctxA)
	substituteB := teacherIn(t, ctxB, "198002")

	_, err := scheduling.AssignSubstitute(ctxB, scheduling.SubstituteInput{
		ScheduleID: entryA.ID, SubstituteTeacherID: substituteB.ID, Date: parseDate(t, "2026-07-20"), Reason: "Sakit",
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404 for another school's schedule", err)
	}
}

func TestAssignValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)
	substitute := teacherIn(t, ctx, "198002")

	if _, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Reason: "Sakit"}); !isStatus(err, 422) {
		t.Fatalf("zero date error = %v, want 422", err)
	}
	if _, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Date: parseDate(t, "2026-07-20")}); !isStatus(err, 422) {
		t.Fatalf("empty reason error = %v, want 422", err)
	}
	if _, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Date: parseDate(t, "2026-07-20"), Reason: strings.Repeat("a", 256)}); !isStatus(err, 422) {
		t.Fatalf("long reason error = %v, want 422", err)
	}
}

func TestCompleteSubstitute(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)
	substitute := teacherIn(t, ctx, "198002")

	assignment, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Date: parseDate(t, "2026-07-20"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := scheduling.CompleteSubstitute(ctx, assignment.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.CompleteSubstitute(ctx, assignment.ID); !isStatus(err, 422) {
		t.Fatalf("second complete error = %v, want 422", err)
	}
}

func TestCancelSubstitute(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)
	substitute := teacherIn(t, ctx, "198002")

	assignment, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Date: parseDate(t, "2026-07-20"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}

	if err := scheduling.CancelSubstitute(ctx, assignment.ID); err != nil {
		t.Fatal(err)
	}
	if err := scheduling.CancelSubstitute(ctx, assignment.ID); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}

	stored, err := model.Query[schedmodels.SubstituteAssignment]().WhereEq("id", assignment.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != schedmodels.SubstituteStatusCancelled {
		t.Fatalf("status = %q, want cancelled", stored.Status)
	}
}

func TestSubstituteAssignmentsFiltersDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	entry := scheduleEntry(t, ctx)
	substitute := teacherIn(t, ctx, "198002")

	for _, day := range []string{"2026-07-20", "2026-07-21"} {
		if _, err := scheduling.AssignSubstitute(ctx, scheduling.SubstituteInput{ScheduleID: entry.ID, SubstituteTeacherID: substitute.ID, Date: parseDate(t, day), Reason: "Sakit"}); err != nil {
			t.Fatal(err)
		}
	}

	filtered, err := scheduling.SubstituteAssignments(ctx, parseDate(t, "2026-07-20"))
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 {
		t.Fatalf("filtered = %d, want 1", len(filtered))
	}

	all, err := scheduling.SubstituteAssignments(ctx, date.Date{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("all = %d, want 2", len(all))
	}
}

func TestManageSubstitutesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, scheduling.PermissionSubstitutesManage)

	if allowed, err := auth.Can(ctx, policies.ManageSubstitutes(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageSubstitutes(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func scheduleEntry(t *testing.T, ctx context.Context) schedmodels.Schedule {
	t.Helper()

	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	subject := subjectRow(t, ctx, grade.ID, "MTK-7")
	teacher := teacherIn(t, ctx, "198001")
	period := periodRow(t, ctx, 1)

	entry, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{
		ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *entry
}
