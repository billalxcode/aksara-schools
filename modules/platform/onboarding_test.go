package platform_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestOnboardingStartsPending(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := onboardingContext(t, client, school)

	summary, err := platform.Onboarding(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if summary.Total == 0 || len(summary.Items) != summary.Total {
		t.Fatalf("summary = %+v, want a catalog with one item each", summary)
	}
	if summary.Completed != 0 {
		t.Fatalf("completed = %d, want 0", summary.Completed)
	}
	for _, item := range summary.Items {
		if item.Status != platformmodels.OnboardingStatusPending {
			t.Fatalf("item = %+v, want pending", item)
		}
	}
}

func TestCompleteOnboardingStep(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, user := onboardingContext(t, client, school)

	step, err := platform.CompleteOnboardingStep(ctx, "branding")
	if err != nil {
		t.Fatal(err)
	}

	if step.Status != platformmodels.OnboardingStatusCompleted || step.CompletedAt == nil {
		t.Fatalf("step = %+v, want completed with a time", step)
	}
	if step.CompletedBy == nil || *step.CompletedBy != user.ID {
		t.Fatalf("completed by = %v, want %d", step.CompletedBy, user.ID)
	}

	summary, err := platform.Onboarding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Completed != 1 {
		t.Fatalf("completed = %d, want 1", summary.Completed)
	}
}

func TestCompleteIsIdempotent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := onboardingContext(t, client, school)

	first, err := platform.CompleteOnboardingStep(ctx, "branding")
	if err != nil {
		t.Fatal(err)
	}
	second, err := platform.CompleteOnboardingStep(ctx, "branding")
	if err != nil {
		t.Fatal(err)
	}

	if second.ID != first.ID {
		t.Fatalf("steps = %d then %d, want the same row", first.ID, second.ID)
	}
	if !second.CompletedAt.Equal(*first.CompletedAt) {
		t.Fatalf("completed at changed from %s to %s", first.CompletedAt, second.CompletedAt)
	}
}

func TestSkipOnboardingStep(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := onboardingContext(t, client, school)

	step, err := platform.SkipOnboardingStep(ctx, "data_import")
	if err != nil {
		t.Fatal(err)
	}
	if step.Status != platformmodels.OnboardingStatusSkipped {
		t.Fatalf("status = %q, want skipped", step.Status)
	}

	summary, err := platform.Onboarding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Completed != 0 {
		t.Fatalf("completed = %d, want a skipped step not counted", summary.Completed)
	}
}

func TestCompleteAfterSkip(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := onboardingContext(t, client, school)

	if _, err := platform.SkipOnboardingStep(ctx, "data_import"); err != nil {
		t.Fatal(err)
	}

	step, err := platform.CompleteOnboardingStep(ctx, "data_import")
	if err != nil {
		t.Fatal(err)
	}
	if step.Status != platformmodels.OnboardingStatusCompleted || step.CompletedAt == nil {
		t.Fatalf("step = %+v, want completed", step)
	}
}

func TestSkipKeepsCompleted(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := onboardingContext(t, client, school)

	if _, err := platform.CompleteOnboardingStep(ctx, "branding"); err != nil {
		t.Fatal(err)
	}

	step, err := platform.SkipOnboardingStep(ctx, "branding")
	if err != nil {
		t.Fatal(err)
	}
	if step.Status != platformmodels.OnboardingStatusCompleted {
		t.Fatalf("status = %q, want completed to survive a skip", step.Status)
	}
}

func TestUnknownStep(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx, _ := onboardingContext(t, client, school)

	if _, err := platform.CompleteOnboardingStep(ctx, "missing"); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
	if _, err := platform.SkipOnboardingStep(ctx, "missing"); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestOnboardingIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA, _ := onboardingContext(t, client, schoolA)
	ctxB, _ := onboardingContext(t, client, schoolB)

	if _, err := platform.CompleteOnboardingStep(ctxA, "branding"); err != nil {
		t.Fatal(err)
	}

	summary, err := platform.Onboarding(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Completed != 0 {
		t.Fatalf("school B completed = %d, want 0", summary.Completed)
	}
}

func TestOnboardingRequiresUser(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	// A web request always has the session guard; a nil user is a guest.
	var guest *appmodels.User
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &school), guest)

	if _, err := platform.CompleteOnboardingStep(ctx, "branding"); !isStatus(err, 401) {
		t.Fatalf("error = %v, want 401", err)
	}
}

func TestOnboardingRequiresTenant(t *testing.T) {
	client := testkit.New(t)
	user := client.Create(corefactories.User)
	ctx := auth.WithUser(client.Context(), &user)

	if _, err := platform.Onboarding(ctx); err == nil {
		t.Fatal("Onboarding() without a tenant returned no error")
	}
}

func onboardingContext(t *testing.T, client *laraveltest.Client, school platformmodels.School) (context.Context, appmodels.User) {
	t.Helper()

	user := client.Create(corefactories.User)

	return auth.WithUser(platform.WithSchool(client.Context(), &school), &user), user
}
