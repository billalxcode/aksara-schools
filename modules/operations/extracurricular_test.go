package operations_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"

	"app/modules/operations"
	operationsmodels "app/modules/operations/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateExtracurricular(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	advisor := teacherIn(t, ctx)

	activity, err := operations.CreateExtracurricular(ctx, operations.ExtracurricularInput{
		Name: "  Pramuka  ", Description: "Kegiatan kepramukaan", Category: "leadership", AdvisorID: &advisor.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if activity.Name != "Pramuka" || activity.AdvisorID == nil || activity.Status != operationsmodels.ActivityActive {
		t.Fatalf("activity = %+v, want the trimmed name, advisor, and active status", activity)
	}

	rows, err := operations.Extracurriculars(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("activities = %d, want 1", len(rows))
	}
}

func TestExtracurricularValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	long := make([]byte, 101)
	for i := range long {
		long[i] = 'a'
	}

	cases := []operations.ExtracurricularInput{
		{Name: " "},
		{Name: string(long)},
		{Name: "Pramuka", Category: "Leadership"},
	}
	for _, in := range cases {
		if _, err := operations.CreateExtracurricular(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateExtracurricular(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestAdvisorIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	advisorA := teacherIn(t, ctxA)

	if _, err := operations.CreateExtracurricular(ctxB, operations.ExtracurricularInput{Name: "Pramuka", AdvisorID: &advisorA.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestAdvisorMustBeActive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	advisor := teacherIn(t, ctx)

	if _, err := people.SetTeacherStatus(ctx, advisor.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	if _, err := operations.CreateExtracurricular(ctx, operations.ExtracurricularInput{Name: "Pramuka", AdvisorID: &advisor.ID}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestJoinExtracurricular(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	activity := activityIn(t, ctx)
	student := studentIn(t, ctx)

	member, err := operations.JoinExtracurricular(ctx, activity.ID, operations.MembershipInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")})
	if err != nil {
		t.Fatal(err)
	}
	if member.Status != operationsmodels.MemberActive || member.LeftOn != nil {
		t.Fatalf("member = %+v, want an active membership", member)
	}
}

func TestJoinDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	activity := activityIn(t, ctx)
	student := studentIn(t, ctx)

	in := operations.MembershipInput{StudentID: student.ID}
	if _, err := operations.JoinExtracurricular(ctx, activity.ID, in); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.JoinExtracurricular(ctx, activity.ID, in); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestJoinAfterLeaveReactivates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	activity := activityIn(t, ctx)
	student := studentIn(t, ctx)

	original, err := operations.JoinExtracurricular(ctx, activity.ID, operations.MembershipInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := operations.LeaveExtracurricular(ctx, activity.ID, student.ID, parseDate(t, "2026-09-01")); err != nil {
		t.Fatal(err)
	}

	rejoined, err := operations.JoinExtracurricular(ctx, activity.ID, operations.MembershipInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-10-01")})
	if err != nil {
		t.Fatal(err)
	}
	if rejoined.ID != original.ID {
		t.Fatalf("rejoined = %d, want the same row %d", rejoined.ID, original.ID)
	}
	if rejoined.Status != operationsmodels.MemberActive || rejoined.LeftOn != nil {
		t.Fatalf("member = %+v, want it active again with no left date", rejoined)
	}
}

func TestJoinRelationScoping(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	activityA := activityIn(t, ctxA)
	studentB := studentIn(t, ctxB)

	if _, err := operations.JoinExtracurricular(ctxB, activityA.ID, operations.MembershipInput{StudentID: studentB.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestJoinValidatesDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	activity := activityIn(t, ctx)
	student := studentIn(t, ctx)

	if _, err := operations.JoinExtracurricular(ctx, activity.ID, operations.MembershipInput{StudentID: student.ID, JoinedOn: parseDate(t, "2999-01-01")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestLeaveExtracurricular(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	activity := activityIn(t, ctx)
	student := studentIn(t, ctx)

	if _, err := operations.JoinExtracurricular(ctx, activity.ID, operations.MembershipInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")}); err != nil {
		t.Fatal(err)
	}

	left, err := operations.LeaveExtracurricular(ctx, activity.ID, student.ID, parseDate(t, "2026-09-01"))
	if err != nil {
		t.Fatal(err)
	}
	if left.Status != operationsmodels.MemberLeft || left.LeftOn == nil {
		t.Fatalf("member = %+v, want left with a date", left)
	}

	if _, err := operations.LeaveExtracurricular(ctx, activity.ID, student.ID, parseDate(t, "2026-09-02")); !isStatus(err, 422) {
		t.Fatalf("second leave error = %v, want 422", err)
	}

	if _, err := operations.JoinExtracurricular(ctx, activity.ID, operations.MembershipInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-10-01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.LeaveExtracurricular(ctx, activity.ID, student.ID, parseDate(t, "2026-09-15")); !isStatus(err, 422) {
		t.Fatalf("date before join error = %v, want 422", err)
	}
}

func TestMembersList(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	activity := activityIn(t, ctx)

	for range 2 {
		student := studentIn(t, ctx)
		if _, err := operations.JoinExtracurricular(ctx, activity.ID, operations.MembershipInput{StudentID: student.ID}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := operations.ExtracurricularMembers(ctx, activity.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
}

func TestViewExtracurricularPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionExtracurricularView)

	if allowed, err := auth.Can(ctx, policies.ViewExtracurricular(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewExtracurricular(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageExtracurricularPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionExtracurricularManage)

	if allowed, err := auth.Can(ctx, policies.ManageExtracurricular(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func activityIn(t *testing.T, ctx context.Context) operationsmodels.Extracurricular {
	t.Helper()

	activity, err := operations.CreateExtracurricular(ctx, operations.ExtracurricularInput{Name: "Pramuka"})
	if err != nil {
		t.Fatal(err)
	}

	return *activity
}
