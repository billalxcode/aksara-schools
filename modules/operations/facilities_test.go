package operations_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/modules/operations"
	operationsmodels "app/modules/operations/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateFacility(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	facility, err := operations.CreateFacility(ctx, operations.FacilityInput{Code: "R-01", Name: "  Ruang Guru  ", Type: operationsmodels.FacilityOffice, Capacity: 20, Location: "Lantai 1"})
	if err != nil {
		t.Fatal(err)
	}
	if facility.Name != "Ruang Guru" || facility.Status != operationsmodels.FacilityActive {
		t.Fatalf("facility = %+v, want the trimmed name and active status", facility)
	}

	rows, err := operations.Facilities(ctx, operations.FacilityFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("facilities = %d, want 1", len(rows))
	}
}

func TestFacilityValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := []operations.FacilityInput{
		{Code: "R 01", Name: "Ruang"},
		{Code: "R-01", Name: " "},
		{Code: "R-01", Name: "Ruang", Type: "warehouse"},
		{Code: "R-01", Name: "Ruang", Capacity: -1},
		{Code: "R-01", Name: "Ruang", Capacity: 5001},
	}
	for _, in := range cases {
		if _, err := operations.CreateFacility(ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateFacility(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestFacilityDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := operations.FacilityInput{Code: "R-01", Name: "Ruang"}
	if _, err := operations.CreateFacility(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Name = "Ruang Lain"
	if _, err := operations.CreateFacility(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestReserveFacility(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	facility := facilityIn(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	reservation, err := operations.ReserveFacility(ctx, operations.ReservationInput{
		FacilityID: facility.ID, Title: "  Rapat  ", Purpose: "Koordinasi", StartsAt: start, EndsAt: start.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if reservation.Title != "Rapat" || reservation.Status != operationsmodels.ReservationScheduled {
		t.Fatalf("reservation = %+v, want a scheduled trimmed booking", reservation)
	}
}

func TestReserveRejectsOverlap(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	facility := facilityIn(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	if _, err := operations.ReserveFacility(ctx, operations.ReservationInput{FacilityID: facility.ID, Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.ReserveFacility(ctx, operations.ReservationInput{FacilityID: facility.ID, Title: "Lain", StartsAt: start.Add(30 * time.Minute), EndsAt: start.Add(90 * time.Minute)}); !isStatus(err, 422) {
		t.Fatalf("overlap error = %v, want 422", err)
	}
	if _, err := operations.ReserveFacility(ctx, operations.ReservationInput{FacilityID: facility.ID, Title: "Lanjutan", StartsAt: start.Add(time.Hour), EndsAt: start.Add(2 * time.Hour)}); err != nil {
		t.Fatalf("adjacent booking = %v, want it allowed", err)
	}
}

func TestReserveRejectsInactiveFacility(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	facility := facilityIn(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	if _, err := model.Query[operationsmodels.Facility]().WhereEq("id", facility.ID).Update(ctx, db.Values{"status": operationsmodels.FacilityMaintenance}); err != nil {
		t.Fatal(err)
	}

	_, err := operations.ReserveFacility(ctx, operations.ReservationInput{FacilityID: facility.ID, Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestReserveValidatesTimes(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	facility := facilityIn(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	cases := []operations.ReservationInput{
		{FacilityID: facility.ID, Title: "Rapat"},
		{FacilityID: facility.ID, Title: "Rapat", StartsAt: start, EndsAt: start.Add(-time.Hour)},
		{FacilityID: facility.ID, Title: " ", StartsAt: start, EndsAt: start.Add(time.Hour)},
	}
	for _, in := range cases {
		if _, err := operations.ReserveFacility(ctx, in); !isStatus(err, 422) {
			t.Errorf("ReserveFacility(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestFacilityIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	facilityA := facilityIn(t, ctxA)
	start := time.Now().UTC().Add(time.Hour)

	_, err := operations.ReserveFacility(ctxB, operations.ReservationInput{FacilityID: facilityA.ID, Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCancelReservation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	facility := facilityIn(t, ctx)
	start := time.Now().UTC().Add(time.Hour)

	reservation, err := operations.ReserveFacility(ctx, operations.ReservationInput{FacilityID: facility.ID, Title: "Rapat", StartsAt: start, EndsAt: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	cancelled, err := operations.CancelReservation(ctx, reservation.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != operationsmodels.ReservationCancelled {
		t.Fatalf("status = %q, want cancelled", cancelled.Status)
	}

	if _, err := operations.CancelReservation(ctx, reservation.ID); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}
}

func TestFacilityReservationsFilterRange(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	facility := facilityIn(t, ctx)
	base := time.Now().UTC().Truncate(time.Hour).Add(24 * time.Hour)

	for _, offset := range []time.Duration{0, 48 * time.Hour} {
		if _, err := operations.ReserveFacility(ctx, operations.ReservationInput{FacilityID: facility.ID, Title: "Rapat", StartsAt: base.Add(offset), EndsAt: base.Add(offset + time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := operations.FacilityReservations(ctx, facility.ID, base.Add(-time.Hour), base.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want the one reservation in range", len(rows))
	}

	all, err := operations.FacilityReservations(ctx, facility.ID, time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("all = %d, want 2", len(all))
	}

	if _, err := operations.FacilityReservations(ctx, facility.ID, base.Add(2*time.Hour), base); !isStatus(err, 422) {
		t.Fatalf("inverted range error = %v, want 422", err)
	}
}

func TestViewFacilitiesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionFacilitiesView)

	if allowed, err := auth.Can(ctx, policies.ViewFacilities(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewFacilities(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageFacilitiesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, operations.PermissionFacilitiesManage)

	if allowed, err := auth.Can(ctx, policies.ManageFacilities(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}

func facilityIn(t *testing.T, ctx context.Context) operationsmodels.Facility {
	t.Helper()

	facility, err := operations.CreateFacility(ctx, operations.FacilityInput{Code: "R-01", Name: "Ruang Guru"})
	if err != nil {
		t.Fatal(err)
	}

	return *facility
}
