package scheduling_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	corefactories "app/database/factories"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateLeaveType(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	row, err := scheduling.CreateLeaveType(ctx, scheduling.LeaveTypeInput{Code: "sakit", Name: "Sakit", IsPaid: true})
	if err != nil {
		t.Fatal(err)
	}
	if !row.IsPaid || row.Code != "sakit" {
		t.Fatalf("type = %+v, want the stored values", row)
	}

	types, err := scheduling.LeaveTypes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 1 {
		t.Fatalf("types = %d, want 1", len(types))
	}
}

func TestLeaveTypeValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, in := range []scheduling.LeaveTypeInput{
		{Code: "Sakit-Izin", Name: "Sakit"},
		{Code: "sakit", Name: " "},
	} {
		if _, err := scheduling.CreateLeaveType(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateLeaveType(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestLeaveTypeDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := scheduling.LeaveTypeInput{Code: "sakit", Name: "Sakit"}
	if _, err := scheduling.CreateLeaveType(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.CreateLeaveType(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestRequestLeaveForPeople(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")
	teacher := teacherIn(t, ctx, "198001")
	staff := staffIn(t, ctx, "S-001")

	cases := map[string]scheduling.LeaveRequestInput{
		"student": {LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"},
		"teacher": {LeaveTypeID: leaveType.ID, TeacherID: &teacher.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Cuti"},
		"staff":   {LeaveTypeID: leaveType.ID, StaffID: &staff.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Izin"},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			request, err := scheduling.RequestLeave(ctx, in)
			if err != nil {
				t.Fatal(err)
			}
			if request.Status != schedmodels.LeaveStatusPending {
				t.Fatalf("status = %q, want pending", request.Status)
			}
		})
	}
}

func TestRequestRequiresExactlyOneRequester(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")
	teacher := teacherIn(t, ctx, "198001")

	none := scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"}
	if _, err := scheduling.RequestLeave(ctx, none); !isStatus(err, 422) {
		t.Fatalf("none error = %v, want 422", err)
	}

	both := none
	both.StudentID = &student.ID
	both.TeacherID = &teacher.ID
	if _, err := scheduling.RequestLeave(ctx, both); !isStatus(err, 422) {
		t.Fatalf("both error = %v, want 422", err)
	}
}

func TestRequestRejectsOtherSchoolPeople(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	leaveTypeA := leaveTypeIn(t, ctxA)
	studentA := studentIn(t, ctxA, "2026001")

	_, err := scheduling.RequestLeave(ctxB, scheduling.LeaveRequestInput{
		LeaveTypeID: leaveTypeA.ID, StudentID: &studentA.ID,
		StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit",
	})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestRequestValidatesDatesAndReason(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")

	valid := scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"}
	cases := map[string]func(*scheduling.LeaveRequestInput){
		"inverted dates": func(in *scheduling.LeaveRequestInput) { in.EndsOn = in.StartsOn.AddDays(-1) },
		"zero date":      func(in *scheduling.LeaveRequestInput) { in.StartsOn = dateZero() },
		"empty reason":   func(in *scheduling.LeaveRequestInput) { in.Reason = " " },
		"long reason":    func(in *scheduling.LeaveRequestInput) { in.Reason = strings.Repeat("a", 2001) },
		"long range":     func(in *scheduling.LeaveRequestInput) { in.EndsOn = in.StartsOn.AddDays(367) },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := scheduling.RequestLeave(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestRequestRejectsOverlap(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")
	other := studentIn(t, ctx, "2026002")

	if _, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-05"), Reason: "Sakit"}); err != nil {
		t.Fatal(err)
	}

	overlap := scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-04"), EndsOn: parseDate(t, "2026-08-08"), Reason: "Sakit"}
	if _, err := scheduling.RequestLeave(ctx, overlap); !isStatus(err, 422) {
		t.Fatalf("overlap error = %v, want 422", err)
	}

	overlap.StudentID = &other.ID
	if _, err := scheduling.RequestLeave(ctx, overlap); err != nil {
		t.Fatalf("another student's overlapping dates = %v, want it allowed", err)
	}
}

func TestApproveLeave(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")
	decider := client.Create(corefactories.User)

	request, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}

	approved, err := scheduling.ApproveLeave(ctx, request.ID, &decider.ID, "Disetujui")
	if err != nil {
		t.Fatal(err)
	}
	if approved.Status != schedmodels.LeaveStatusApproved || approved.DecidedAt == nil || approved.DecidedBy == nil {
		t.Fatalf("request = %+v, want approved with a decision", approved)
	}
}

func TestRejectLeave(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")

	request, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}

	rejected, err := scheduling.RejectLeave(ctx, request.ID, nil, "Bukti kurang")
	if err != nil {
		t.Fatal(err)
	}
	if rejected.Status != schedmodels.LeaveStatusRejected || rejected.DecisionNote == nil {
		t.Fatalf("request = %+v, want rejected with a note", rejected)
	}
}

func TestCancelLeave(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")

	pending, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := scheduling.CancelLeave(ctx, pending.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != schedmodels.LeaveStatusCancelled {
		t.Fatalf("status = %q, want cancelled", cancelled.Status)
	}
	if _, err := scheduling.CancelLeave(ctx, pending.ID); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}

	approved, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-09-01"), EndsOn: parseDate(t, "2026-09-02"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.ApproveLeave(ctx, approved.ID, nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.CancelLeave(ctx, approved.ID); err != nil {
		t.Fatalf("cancelling an approved leave = %v, want it allowed", err)
	}
}

func TestDecideTwice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")

	request, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.ApproveLeave(ctx, request.ID, nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.RejectLeave(ctx, request.ID, nil, ""); !isStatus(err, 422) {
		t.Fatalf("second decision error = %v, want 422", err)
	}
}

func TestLeaveRequestsFilter(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	leaveType := leaveTypeIn(t, ctx)
	student := studentIn(t, ctx, "2026001")

	pending, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}
	approved, err := scheduling.RequestLeave(ctx, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-09-01"), EndsOn: parseDate(t, "2026-09-02"), Reason: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.ApproveLeave(ctx, approved.ID, nil, ""); err != nil {
		t.Fatal(err)
	}

	rows, err := scheduling.LeaveRequests(ctx, schedmodels.LeaveStatusPending)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ID != pending.ID {
		t.Fatalf("rows = %+v, want only the pending request", rows)
	}

	if _, err := scheduling.LeaveRequests(ctx, "unknown"); !isStatus(err, 422) {
		t.Fatalf("invalid filter error = %v, want 422", err)
	}
}

func TestLeaveRequestsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	leaveType := leaveTypeIn(t, ctxA)
	student := studentIn(t, ctxA, "2026001")

	if _, err := scheduling.RequestLeave(ctxA, scheduling.LeaveRequestInput{LeaveTypeID: leaveType.ID, StudentID: &student.ID, StartsOn: parseDate(t, "2026-08-01"), EndsOn: parseDate(t, "2026-08-02"), Reason: "Sakit"}); err != nil {
		t.Fatal(err)
	}

	rows, err := scheduling.LeaveRequests(ctxB, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", rows)
	}
}

func TestManageLeavePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, scheduling.PermissionLeaveManage)

	if allowed, err := auth.Can(ctx, policies.ManageLeave(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageLeave(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func leaveTypeIn(t *testing.T, ctx context.Context) schedmodels.LeaveType {
	t.Helper()

	row, err := scheduling.CreateLeaveType(ctx, scheduling.LeaveTypeInput{Code: "sakit", Name: "Sakit"})
	if err != nil {
		t.Fatal(err)
	}

	return *row
}

func dateZero() date.Date {
	return date.Date{}
}
