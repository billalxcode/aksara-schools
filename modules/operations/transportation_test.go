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

func TestCreateTransportRoute(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	route, err := operations.CreateTransportRoute(ctx, operations.RouteInput{Code: "R-01", Name: "  Rute Pagi  ", Description: "Antar jemput"})
	if err != nil {
		t.Fatal(err)
	}
	if route.Name != "Rute Pagi" || !route.IsActive {
		t.Fatalf("route = %+v, want the trimmed name and active state", route)
	}

	rows, err := operations.TransportRoutes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("routes = %d, want 1", len(rows))
	}
}

func TestRouteValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, in := range []operations.RouteInput{
		{Code: "R 01", Name: "Rute"},
		{Code: "R-01", Name: " "},
	} {
		if _, err := operations.CreateTransportRoute(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateTransportRoute(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestRouteDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := operations.RouteInput{Code: "R-01", Name: "Rute"}
	if _, err := operations.CreateTransportRoute(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Name = "Rute Lain"
	if _, err := operations.CreateTransportRoute(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestAddTransportStop(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)

	for _, sequence := range []int{2, 1} {
		if _, err := operations.AddTransportStop(ctx, route.ID, operations.StopInput{Name: "Halte", Sequence: sequence}); err != nil {
			t.Fatal(err)
		}
	}

	stops, err := operations.TransportStops(ctx, route.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stops) != 2 || stops[0].Sequence != 1 || stops[1].Sequence != 2 {
		t.Fatalf("stops = %+v, want them ordered by sequence", stops)
	}
}

func TestStopSequenceUnique(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)

	if _, err := operations.AddTransportStop(ctx, route.ID, operations.StopInput{Name: "Halte", Sequence: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.AddTransportStop(ctx, route.ID, operations.StopInput{Name: "Halte Lain", Sequence: 1}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestStopRouteIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	routeA := routeIn(t, ctxA)

	if _, err := operations.AddTransportStop(ctxB, routeA.ID, operations.StopInput{Name: "Halte", Sequence: 1}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestJoinTransport(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)
	student := studentIn(t, ctx)

	member, err := operations.JoinTransport(ctx, route.ID, operations.TransportMemberInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")})
	if err != nil {
		t.Fatal(err)
	}
	if member.Status != operationsmodels.MemberActive || member.LeftOn != nil {
		t.Fatalf("member = %+v, want an active membership", member)
	}
}

func TestTransportJoinDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)
	student := studentIn(t, ctx)

	in := operations.TransportMemberInput{StudentID: student.ID}
	if _, err := operations.JoinTransport(ctx, route.ID, in); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.JoinTransport(ctx, route.ID, in); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestTransportJoinAfterLeaveReactivates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)
	student := studentIn(t, ctx)

	original, err := operations.JoinTransport(ctx, route.ID, operations.TransportMemberInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := operations.LeaveTransport(ctx, route.ID, student.ID, parseDate(t, "2026-09-01")); err != nil {
		t.Fatal(err)
	}

	rejoined, err := operations.JoinTransport(ctx, route.ID, operations.TransportMemberInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-10-01")})
	if err != nil {
		t.Fatal(err)
	}
	if rejoined.ID != original.ID || rejoined.Status != operationsmodels.MemberActive || rejoined.LeftOn != nil {
		t.Fatalf("rejoined = %+v, want the same row active again", rejoined)
	}
}

func TestJoinStopMustBelongToRoute(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := routeIn(t, ctx)
	second := routeIn(t, ctx, "R-02")
	student := studentIn(t, ctx)

	stop, err := operations.AddTransportStop(ctx, second.ID, operations.StopInput{Name: "Halte", Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}

	_, err = operations.JoinTransport(ctx, first.ID, operations.TransportMemberInput{StudentID: student.ID, StopID: &stop.ID})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestJoinStudentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	routeA := routeIn(t, ctxA)
	studentB := studentIn(t, ctxB)

	if _, err := operations.JoinTransport(ctxB, routeA.ID, operations.TransportMemberInput{StudentID: studentB.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestTransportJoinValidatesDate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)
	student := studentIn(t, ctx)

	if _, err := operations.JoinTransport(ctx, route.ID, operations.TransportMemberInput{StudentID: student.ID, JoinedOn: parseDate(t, "2999-01-01")}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestLeaveTransport(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)
	student := studentIn(t, ctx)

	if _, err := operations.JoinTransport(ctx, route.ID, operations.TransportMemberInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-08-01")}); err != nil {
		t.Fatal(err)
	}

	left, err := operations.LeaveTransport(ctx, route.ID, student.ID, parseDate(t, "2026-09-01"))
	if err != nil {
		t.Fatal(err)
	}
	if left.Status != operationsmodels.MemberLeft || left.LeftOn == nil {
		t.Fatalf("member = %+v, want left with a date", left)
	}

	if _, err := operations.LeaveTransport(ctx, route.ID, student.ID, parseDate(t, "2026-09-02")); !isStatus(err, 422) {
		t.Fatalf("second leave error = %v, want 422", err)
	}

	if _, err := operations.JoinTransport(ctx, route.ID, operations.TransportMemberInput{StudentID: student.ID, JoinedOn: parseDate(t, "2026-10-01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.LeaveTransport(ctx, route.ID, student.ID, parseDate(t, "2026-09-15")); !isStatus(err, 422) {
		t.Fatalf("date before join error = %v, want 422", err)
	}
}

func TestTransportMembers(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	route := routeIn(t, ctx)

	for range 2 {
		student := studentIn(t, ctx)
		if _, err := operations.JoinTransport(ctx, route.ID, operations.TransportMemberInput{StudentID: student.ID}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := operations.TransportMembers(ctx, route.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
}

func TestViewTransportationPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionTransportationView)

	if allowed, err := auth.Can(ctx, policies.ViewTransportation(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewTransportation(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageTransportationPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionTransportationManage)

	if allowed, err := auth.Can(ctx, policies.ManageTransportation(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func routeIn(t *testing.T, ctx context.Context, code ...string) operationsmodels.TransportRoute {
	t.Helper()

	routeCode := "R-01"
	if len(code) > 0 {
		routeCode = code[0]
	}
	route, err := operations.CreateTransportRoute(ctx, operations.RouteInput{Code: routeCode, Name: "Rute"})
	if err != nil {
		t.Fatal(err)
	}

	return *route
}
