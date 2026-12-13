package operations_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"

	"app/modules/operations"
	operationsmodels "app/modules/operations/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateHostelRoom(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	room, err := operations.CreateHostelRoom(ctx, operations.HostelRoomInput{Code: "A-01", Name: "  Kamar A  ", Capacity: 4, Gender: operationsmodels.HostelMale})
	if err != nil {
		t.Fatal(err)
	}
	if room.Name != "Kamar A" || room.Gender != operationsmodels.HostelMale {
		t.Fatalf("room = %+v, want the trimmed name and gender", room)
	}

	rows, err := operations.HostelRooms(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rooms = %d, want 1", len(rows))
	}
}

func TestHostelRoomValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []operations.HostelRoomInput{
		{Code: "A 01", Name: "Kamar", Capacity: 4},
		{Code: "A-01", Name: " ", Capacity: 4},
		{Code: "A-01", Name: "Kamar", Capacity: 0},
		{Code: "A-01", Name: "Kamar", Capacity: 101},
		{Code: "A-01", Name: "Kamar", Capacity: 4, Gender: "other"},
	}
	for _, in := range cases {
		if _, err := operations.CreateHostelRoom(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateHostelRoom(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestHostelRoomDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := operations.HostelRoomInput{Code: "A-01", Name: "Kamar", Capacity: 4}
	if _, err := operations.CreateHostelRoom(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Name = "Kamar Lain"
	if _, err := operations.CreateHostelRoom(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestAssignHostelResident(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	room := hostelRoomIn(t, ctx)
	student := studentIn(t, ctx)

	resident, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")})
	if err != nil {
		t.Fatal(err)
	}
	if resident.Status != operationsmodels.MemberActive || resident.LeftOn != nil {
		t.Fatalf("resident = %+v, want an active stay", resident)
	}
}

func TestAssignRespectsCapacity(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	room, err := operations.CreateHostelRoom(ctx, operations.HostelRoomInput{Code: "A-01", Name: "Kamar", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	first := studentIn(t, ctx)
	second := studentIn(t, ctx)

	if _, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: first.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: second.ID}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssignDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	room := hostelRoomIn(t, ctx)
	student := studentIn(t, ctx)

	in := operations.ResidentInput{StudentID: student.ID}
	if _, err := operations.AssignHostelResident(ctx, room.ID, in); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.AssignHostelResident(ctx, room.ID, in); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssignAfterLeaveReactivates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	room := hostelRoomIn(t, ctx)
	student := studentIn(t, ctx)

	original, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := operations.RemoveHostelResident(ctx, room.ID, student.ID, parseDate(t, "2026-09-01")); err != nil {
		t.Fatal(err)
	}

	rejoined, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-10-01")})
	if err != nil {
		t.Fatal(err)
	}
	if rejoined.ID != original.ID || rejoined.Status != operationsmodels.MemberActive || rejoined.LeftOn != nil {
		t.Fatalf("rejoined = %+v, want the same row active again", rejoined)
	}
}

func TestAssignStudentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	roomA := hostelRoomIn(t, ctxA)
	studentB := studentIn(t, ctxB)

	if _, err := operations.AssignHostelResident(ctxB, roomA.ID, operations.ResidentInput{StudentID: studentB.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestAssignValidatesDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	room := hostelRoomIn(t, ctx)
	student := studentIn(t, ctx)

	if _, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: student.ID, JoinedOn: parseDate(t, "2999-01-01")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestRemoveHostelResident(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	room := hostelRoomIn(t, ctx)
	student := studentIn(t, ctx)

	if _, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")}); err != nil {
		t.Fatal(err)
	}

	left, err := operations.RemoveHostelResident(ctx, room.ID, student.ID, parseDate(t, "2026-09-01"))
	if err != nil {
		t.Fatal(err)
	}
	if left.Status != operationsmodels.MemberLeft || left.LeftOn == nil {
		t.Fatalf("resident = %+v, want left with a date", left)
	}

	if _, err := operations.RemoveHostelResident(ctx, room.ID, student.ID, parseDate(t, "2026-09-02")); !isStatus(err, 422) {
		t.Fatalf("second remove error = %v, want 422", err)
	}

	if _, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-10-01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.RemoveHostelResident(ctx, room.ID, student.ID, parseDate(t, "2026-09-15")); !isStatus(err, 422) {
		t.Fatalf("date before join error = %v, want 422", err)
	}
}

func TestHostelResidents(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	room := hostelRoomIn(t, ctx)

	for range 2 {
		student := studentIn(t, ctx)
		if _, err := operations.AssignHostelResident(ctx, room.ID, operations.ResidentInput{StudentID: student.ID}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := operations.HostelResidents(ctx, room.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
}

func TestViewHostelPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionHostelView)

	if allowed, err := auth.Can(ctx, policies.ViewHostel(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewHostel(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageHostelPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionHostelManage)

	if allowed, err := auth.Can(ctx, policies.ManageHostel(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func hostelRoomIn(t *testing.T, ctx context.Context) operationsmodels.HostelRoom {
	t.Helper()

	room, err := operations.CreateHostelRoom(ctx, operations.HostelRoomInput{Code: "A-01", Name: "Kamar", Capacity: 4})
	if err != nil {
		t.Fatal(err)
	}

	return *room
}
