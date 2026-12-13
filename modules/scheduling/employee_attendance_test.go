package scheduling_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
	testkit "app/tests"
)

func TestRecordTeacherAttendance(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := teacherIn(t, ctx, "198001")
	in := time.Date(2026, 8, 3, 7, 0, 0, 0, time.UTC)
	out := in.Add(8 * time.Hour)

	record, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{
		TeacherID: &teacher.ID, Date: parseDate(t, "2026-08-03"), Status: schedmodels.AttendancePresent, CheckInAt: &in, CheckOutAt: &out,
	})
	if err != nil {
		t.Fatal(err)
	}

	if record.TeacherID == nil || *record.TeacherID != teacher.ID || record.StaffID != nil {
		t.Fatalf("record = %+v, want only the teacher", record)
	}
	if record.CheckInAt == nil || record.CheckOutAt == nil {
		t.Fatal("check-in/out times are empty")
	}
}

func TestRecordStaffAttendance(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	staff := staffIn(t, ctx, "S-001")

	record, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{
		StaffID: &staff.ID, Date: parseDate(t, "2026-08-03"), Status: schedmodels.AttendanceLate,
	})
	if err != nil {
		t.Fatal(err)
	}

	if record.StaffID == nil || *record.StaffID != staff.ID || record.TeacherID != nil {
		t.Fatalf("record = %+v, want only the staff member", record)
	}
}

func TestRecordRequiresExactlyOneEmployee(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := teacherIn(t, ctx, "198001")
	staff := staffIn(t, ctx, "S-001")
	on := parseDate(t, "2026-08-03")

	if _, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{TeacherID: &teacher.ID, StaffID: &staff.ID, Date: on, Status: schedmodels.AttendancePresent}); !isStatus(err, 422) {
		t.Fatalf("both error = %v, want 422", err)
	}
	if _, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{Date: on, Status: schedmodels.AttendancePresent}); !isStatus(err, 422) {
		t.Fatalf("none error = %v, want 422", err)
	}
}

func TestRecordRejectsOtherSchoolEmployee(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	teacher := teacherIn(t, ctxA, "198001")
	staff := staffIn(t, ctxA, "S-001")
	on := parseDate(t, "2026-08-03")

	if _, err := scheduling.RecordEmployeeAttendance(ctxB, scheduling.EmployeeAttendanceInput{TeacherID: &teacher.ID, Date: on, Status: schedmodels.AttendancePresent}); !isStatus(err, 404) {
		t.Fatalf("teacher error = %v, want 404", err)
	}
	if _, err := scheduling.RecordEmployeeAttendance(ctxB, scheduling.EmployeeAttendanceInput{StaffID: &staff.ID, Date: on, Status: schedmodels.AttendancePresent}); !isStatus(err, 404) {
		t.Fatalf("staff error = %v, want 404", err)
	}
}

func TestRecordEmployeeValidatesStatus(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := teacherIn(t, ctx, "198001")

	if _, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{TeacherID: &teacher.ID, Date: parseDate(t, "2026-08-03"), Status: "unknown"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestRecordValidatesTimes(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := teacherIn(t, ctx, "198001")
	in := time.Date(2026, 8, 3, 15, 0, 0, 0, time.UTC)
	out := in.Add(-time.Hour)

	_, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{
		TeacherID: &teacher.ID, Date: parseDate(t, "2026-08-03"), Status: schedmodels.AttendancePresent, CheckInAt: &in, CheckOutAt: &out,
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestRecordUpserts(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := teacherIn(t, ctx, "198001")
	on := parseDate(t, "2026-08-03")

	if _, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{TeacherID: &teacher.ID, Date: on, Status: schedmodels.AttendancePresent}); err != nil {
		t.Fatal(err)
	}
	updated, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{TeacherID: &teacher.ID, Date: on, Status: schedmodels.AttendanceSick, Note: "Surat dokter"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != schedmodels.AttendanceSick || updated.Note == nil {
		t.Fatalf("record = %+v, want the sick status and note", updated)
	}

	count, err := model.Query[schedmodels.EmployeeAttendance]().WhereEq("teacher_id", teacher.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want the same row updated", count)
	}
}

func TestEmployeeAttendanceFiltersDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	teacher := teacherIn(t, ctx, "198001")

	for _, day := range []string{"2026-08-03", "2026-08-04"} {
		if _, err := scheduling.RecordEmployeeAttendance(ctx, scheduling.EmployeeAttendanceInput{TeacherID: &teacher.ID, Date: parseDate(t, day), Status: schedmodels.AttendancePresent}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := scheduling.EmployeeAttendance(ctx, parseDate(t, "2026-08-03"))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want only that date", len(rows))
	}

	if _, err := scheduling.EmployeeAttendance(ctx, date.Date{}); !isStatus(err, 422) {
		t.Fatalf("zero date error = %v, want 422", err)
	}
}

func staffIn(t *testing.T, ctx context.Context, nip string) peoplemodels.Staff {
	t.Helper()

	staff, err := people.CreateStaff(ctx, people.StaffInput{
		EmployeeNumber: nip, Name: "Staff " + nip, Gender: peoplemodels.GenderFemale, Position: "Tata Usaha",
	})
	if err != nil {
		t.Fatal(err)
	}

	return *staff
}
