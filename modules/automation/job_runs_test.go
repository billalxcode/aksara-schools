package automation_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	corefactories "app/database/factories"
	"app/modules/automation"
	automationmodels "app/modules/automation/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestStartJobRun(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	run, err := automation.StartJobRun(ctx, "  daily:cleanup  ")
	if err != nil {
		t.Fatal(err)
	}
	if run.SchoolID == nil || *run.SchoolID != school.ID {
		t.Fatalf("school = %v, want %d", run.SchoolID, school.ID)
	}
	if run.JobName != "daily:cleanup" || run.Status != automationmodels.JobRunStarted || run.StartedAt.IsZero() {
		t.Fatalf("run = %+v, want a started, trimmed job", run)
	}
}

func TestStartPlatformJob(t *testing.T) {
	client := testkit.New(t)

	run, err := automation.StartJobRun(client.Context(), "platform:digest")
	if err != nil {
		t.Fatal(err)
	}
	if run.SchoolID != nil {
		t.Fatalf("school = %v, want nil for a platform job", run.SchoolID)
	}
}

func TestStartValidatesName(t *testing.T) {
	client := testkit.New(t)

	if _, err := automation.StartJobRun(client.Context(), " "); !isErrorStatus(err, 422) {
		t.Fatalf("empty name error = %v, want 422", err)
	}
	if _, err := automation.StartJobRun(client.Context(), strings.Repeat("a", 151)); !isErrorStatus(err, 422) {
		t.Fatalf("long name error = %v, want 422", err)
	}
}

func TestFinishSucceeded(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run, err := automation.StartJobRun(ctx, "daily:cleanup")
	if err != nil {
		t.Fatal(err)
	}

	finished, err := automation.FinishJobRun(ctx, run.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if finished.Status != automationmodels.JobRunSucceeded || finished.FinishedAt == nil || finished.Error != nil {
		t.Fatalf("run = %+v, want succeeded with a time and no error", finished)
	}
}

func TestFinishFailed(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run, err := automation.StartJobRun(ctx, "daily:cleanup")
	if err != nil {
		t.Fatal(err)
	}

	finished, err := automation.FinishJobRun(ctx, run.ID, errors.New("boom"))
	if err != nil {
		t.Fatal(err)
	}
	if finished.Status != automationmodels.JobRunFailed || finished.Error == nil || *finished.Error != "boom" {
		t.Fatalf("run = %+v, want failed with the error text", finished)
	}
}

func TestFinishTwice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run, err := automation.StartJobRun(ctx, "daily:cleanup")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := automation.FinishJobRun(ctx, run.ID, nil); err != nil {
		t.Fatal(err)
	}

	if _, err := automation.FinishJobRun(ctx, run.ID, nil); !isErrorStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestFinishCrossSchool(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	run, err := automation.StartJobRun(ctxA, "daily:cleanup")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := automation.FinishJobRun(ctxB, run.ID, nil); !isErrorStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestTenantCannotFinishPlatformJob(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	tenantCtx := platform.WithSchool(client.Context(), &school)

	run, err := automation.StartJobRun(client.Context(), "platform:digest")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := automation.FinishJobRun(tenantCtx, run.ID, nil); !isErrorStatus(err, 404) {
		t.Fatalf("tenant error = %v, want 404", err)
	}
	if _, err := automation.FinishJobRun(client.Context(), run.ID, nil); err != nil {
		t.Fatalf("platform finish = %v, want it allowed", err)
	}
}

func TestJobRunsFilter(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	first, err := automation.StartJobRun(ctxA, "daily:cleanup")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := automation.StartJobRun(ctxA, "daily:digest"); err != nil {
		t.Fatal(err)
	}
	if _, err := automation.FinishJobRun(ctxA, first.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := automation.StartJobRun(ctxB, "daily:cleanup"); err != nil {
		t.Fatal(err)
	}

	byName, err := automation.JobRuns(ctxA, automation.JobRunFilter{JobName: "daily:cleanup"})
	if err != nil {
		t.Fatal(err)
	}
	if len(byName) != 1 {
		t.Fatalf("by name = %d, want 1", len(byName))
	}

	byStatus, err := automation.JobRuns(ctxA, automation.JobRunFilter{Status: automationmodels.JobRunSucceeded})
	if err != nil {
		t.Fatal(err)
	}
	if len(byStatus) != 1 || byStatus[0].ID != first.ID {
		t.Fatalf("by status = %+v, want the finished run", byStatus)
	}

	limited, err := automation.JobRuns(ctxA, automation.JobRunFilter{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(limited) != 1 {
		t.Fatalf("limited = %d, want 1", len(limited))
	}

	other, err := automation.JobRuns(ctxB, automation.JobRunFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 1 || other[0].SchoolID == nil || *other[0].SchoolID != schoolB.ID {
		t.Fatalf("other = %+v, want only school B's run", other)
	}

	if _, err := automation.JobRuns(ctxA, automation.JobRunFilter{Status: "unknown"}); !isErrorStatus(err, 422) {
		t.Fatalf("invalid status error = %v, want 422", err)
	}
}

func TestViewJobRunsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := jobRunPermissionContext(t, client, school, automation.PermissionJobRunsView)

	if allowed, err := auth.Can(ctx, policies.ViewJobRuns(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewJobRuns(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func jobRunPermissionContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
	t.Helper()

	user := client.Create(corefactories.User)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	membership.RoleID = &role.ID

	return auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
}
