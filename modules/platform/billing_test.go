package platform_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestPriceSubscription(t *testing.T) {
	plan := &platformmodels.Plan{
		PricePerStudent: numeric.MustParse("15000"),
		PricePerTeacher: numeric.MustParse("25000"),
		PricePerStaff:   numeric.MustParse("20000"),
	}

	total, err := platform.PriceSubscription(plan, 120, 10, 4)
	if err != nil {
		t.Fatal(err)
	}
	if want := numeric.MustParse("2130000"); !total.Equal(want) {
		t.Fatalf("total = %s, want %s", total, want)
	}

	zero, err := platform.PriceSubscription(plan, 0, 0, 0)
	if err != nil || !zero.IsZero() {
		t.Fatalf("zero total = (%s, %v), want 0", zero, err)
	}

	if _, err := platform.PriceSubscription(plan, -1, 0, 0); !isStatus(err, 422) {
		t.Fatalf("negative seats error = %v, want 422", err)
	}
}

func TestCreatePlan(t *testing.T) {
	client := testkit.New(t)

	plan, err := platform.CreatePlan(client.Context(), platform.PlanInput{
		Code:            " Growth ",
		Name:            "Pertumbuhan",
		PricePerStudent: numeric.MustParse("15000"),
		PricePerTeacher: numeric.MustParse("25000"),
		PricePerStaff:   numeric.MustParse("20000"),
		Currency:        "idr",
	})
	if err != nil {
		t.Fatal(err)
	}

	if plan.Code != "growth" {
		t.Fatalf("code = %q, want %q", plan.Code, "growth")
	}
	if plan.Currency != "IDR" {
		t.Fatalf("currency = %q, want %q", plan.Currency, "IDR")
	}
	if plan.BillingPeriod != platformmodels.BillingPeriodMonthly || plan.Status != platformmodels.PlanStatusActive {
		t.Fatalf("plan = %+v, want a monthly active plan", plan)
	}

	stored, err := model.Query[platformmodels.Plan]().WhereEq("id", plan.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !stored.PricePerStudent.Equal(plan.PricePerStudent) {
		t.Fatalf("stored price = %s, want %s", stored.PricePerStudent, plan.PricePerStudent)
	}
}

func TestCreatePlanRejectsDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	client.Create(platformfactories.Plan, func(plan *platformmodels.Plan) {
		plan.Code = "growth"
	})

	_, err := platform.CreatePlan(client.Context(), platform.PlanInput{Code: "growth", Name: "Growth"})
	if !isStatus(err, 422) {
		t.Fatalf("duplicate plan error = %v, want 422", err)
	}
}

func TestCreatePlanRejectsNegativePrice(t *testing.T) {
	client := testkit.New(t)

	_, err := platform.CreatePlan(client.Context(), platform.PlanInput{
		Code:            "loss",
		Name:            "Loss",
		PricePerStudent: numeric.MustParse("-1"),
	})
	if !isStatus(err, 422) {
		t.Fatalf("negative price error = %v, want 422", err)
	}
}

func TestSubscribeSchoolSnapshotsPrice(t *testing.T) {
	client := testkit.New(t)
	school, plan := billingFixtures(t, client)
	starts := time.Now().UTC().Add(-time.Hour)

	subscription, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{
		SchoolID: school.ID,
		PlanID:   plan.ID,
		Students: 10,
		Teachers: 2,
		Staff:    1,
		StartsAt: starts,
	})
	if err != nil {
		t.Fatal(err)
	}

	want := numeric.MustParse("220000")
	snapshot := subscription.PriceSnapshot.V
	if !snapshot.Total.Equal(want) {
		t.Fatalf("snapshot total = %s, want %s", snapshot.Total, want)
	}
	if snapshot.Students != 10 || snapshot.PlanCode != plan.Code {
		t.Fatalf("snapshot = %+v, want the seat counts and plan code", snapshot)
	}

	stored, err := model.Query[platformmodels.SchoolSubscription]().WhereEq("id", subscription.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !stored.PriceSnapshot.V.Total.Equal(want) {
		t.Fatalf("stored total = %s, want %s", stored.PriceSnapshot.V.Total, want)
	}
}

func TestSnapshotDoesNotFollowPlanPriceChange(t *testing.T) {
	client := testkit.New(t)
	school, plan := billingFixtures(t, client)

	subscription, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{
		SchoolID: school.ID,
		PlanID:   plan.ID,
		Students: 10,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Update(client.Context(), &plan, db.Values{
		"price_per_student": numeric.MustParse("99000"),
	}); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[platformmodels.SchoolSubscription]().WhereEq("id", subscription.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !stored.PriceSnapshot.V.PricePerStudent.Equal(numeric.MustParse("15000")) {
		t.Fatalf("snapshot price = %s, want the frozen 15000", stored.PriceSnapshot.V.PricePerStudent)
	}
}

func TestSubscribeRejectsSecondActive(t *testing.T) {
	client := testkit.New(t)
	school, plan := billingFixtures(t, client)

	if _, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: school.ID, PlanID: plan.ID}); err != nil {
		t.Fatal(err)
	}

	_, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: school.ID, PlanID: plan.ID})
	if !isStatus(err, 422) {
		t.Fatalf("second subscription error = %v, want 422", err)
	}
}

func TestSubscribeRejectsInactivePlan(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	plan := client.Create(platformfactories.Plan, func(plan *platformmodels.Plan) {
		plan.Status = platformmodels.PlanStatusInactive
	})

	_, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: school.ID, PlanID: plan.ID})
	if !isStatus(err, 422) {
		t.Fatalf("inactive plan error = %v, want 422", err)
	}
}

func TestSubscribeRejectsUnknownSchool(t *testing.T) {
	client := testkit.New(t)
	plan := client.Create(platformfactories.Plan)

	_, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: 999999, PlanID: plan.ID})
	if !isStatus(err, 404) {
		t.Fatalf("unknown school error = %v, want 404", err)
	}
}

func TestSubscribeRejectsDuplicateContractNo(t *testing.T) {
	client := testkit.New(t)
	firstSchool, firstPlan := billingFixtures(t, client)
	secondSchool, secondPlan := billingFixtures(t, client)

	if _, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{
		SchoolID: firstSchool.ID, PlanID: firstPlan.ID, ContractNo: "K-2026-001",
	}); err != nil {
		t.Fatal(err)
	}

	_, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{
		SchoolID: secondSchool.ID, PlanID: secondPlan.ID, ContractNo: "K-2026-001",
	})
	if !isStatus(err, 422) {
		t.Fatalf("duplicate contract error = %v, want 422", err)
	}
}

func TestCancelSubscription(t *testing.T) {
	client := testkit.New(t)
	school, plan := billingFixtures(t, client)

	subscription, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: school.ID, PlanID: plan.ID})
	if err != nil {
		t.Fatal(err)
	}

	ends := subscription.StartsAt.Add(24 * time.Hour)
	if err := platform.CancelSubscription(client.Context(), subscription, ends); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[platformmodels.SchoolSubscription]().WhereEq("id", subscription.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != platformmodels.SubscriptionStatusCancelled || stored.EndsAt == nil {
		t.Fatalf("subscription = %+v, want cancelled with an end date", stored)
	}

	if err := platform.CancelSubscription(client.Context(), &stored, ends); !isStatus(err, 422) {
		t.Fatalf("second cancel error = %v, want 422", err)
	}
}

func TestCancelRejectsInvalidDate(t *testing.T) {
	client := testkit.New(t)
	school, plan := billingFixtures(t, client)

	subscription, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: school.ID, PlanID: plan.ID})
	if err != nil {
		t.Fatal(err)
	}

	if err := platform.CancelSubscription(client.Context(), subscription, subscription.StartsAt.Add(-time.Hour)); !isStatus(err, 422) {
		t.Fatalf("invalid end date error = %v, want 422", err)
	}
}

func TestSubscriptionsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA, planA := billingFixtures(t, client)
	schoolB, planB := billingFixtures(t, client)

	if _, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: schoolA.ID, PlanID: planA.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.SubscribeSchool(client.Context(), platform.SubscribeInput{SchoolID: schoolB.ID, PlanID: planB.ID}); err != nil {
		t.Fatal(err)
	}

	rows, err := model.Query[platformmodels.SchoolSubscription]().WhereEq("school_id", schoolA.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].SchoolID != schoolA.ID {
		t.Fatalf("rows = %+v, want only school A", rows)
	}
}

// billingFixtures creates a school and a plan with known per-seat prices.
func billingFixtures(t *testing.T, client *laraveltest.Client) (platformmodels.School, platformmodels.Plan) {
	t.Helper()

	school := client.Create(platformfactories.School)
	plan := client.Create(platformfactories.Plan, func(plan *platformmodels.Plan) {
		plan.PricePerStudent = numeric.MustParse("15000")
		plan.PricePerTeacher = numeric.MustParse("25000")
		plan.PricePerStaff = numeric.MustParse("20000")
	})

	return school, plan
}
