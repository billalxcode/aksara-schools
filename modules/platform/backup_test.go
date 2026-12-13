package platform_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

type fakeBackupDriver struct {
	path  string
	size  int64
	err   error
	calls int
}

func (f *fakeBackupDriver) Backup(_ context.Context, _ *platformmodels.BackupRun) (string, int64, error) {
	f.calls++
	if f.err != nil {
		return "", 0, f.err
	}

	return f.path, f.size, nil
}

func TestStartBackup(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	driver := &fakeBackupDriver{path: "backups/tenant.dump", size: 2048}

	run, err := platform.StartBackup(ctx, platform.BackupInput{}, driver)
	if err != nil {
		t.Fatal(err)
	}

	if run.Status != platformmodels.BackupStatusCompleted {
		t.Fatalf("status = %q, want completed", run.Status)
	}
	if run.SchoolID == nil || *run.SchoolID != school.ID {
		t.Fatalf("school = %v, want %d from context", run.SchoolID, school.ID)
	}
	if run.Type != platformmodels.BackupTypeTenant {
		t.Fatalf("type = %q, want tenant", run.Type)
	}
	if run.StoragePath == nil || *run.StoragePath != "backups/tenant.dump" {
		t.Fatalf("path = %v, want the driver's path", run.StoragePath)
	}
	if run.SizeBytes == nil || *run.SizeBytes != 2048 {
		t.Fatalf("size = %v, want 2048", run.SizeBytes)
	}
	if run.StartedAt == nil || run.FinishedAt == nil {
		t.Fatalf("run = %+v, want start and finish times", run)
	}
	if driver.calls != 1 {
		t.Fatalf("driver calls = %d, want 1", driver.calls)
	}
}

func TestStartBackupFailure(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	driver := &fakeBackupDriver{err: errors.New("disk full")}

	run, err := platform.StartBackup(ctx, platform.BackupInput{}, driver)
	if !errors.Is(err, driver.err) {
		t.Fatalf("error = %v, want the driver error", err)
	}
	if run == nil {
		t.Fatal("StartBackup returned no run on failure")
	}

	stored, err := model.Query[platformmodels.BackupRun]().WhereEq("id", run.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != platformmodels.BackupStatusFailed || stored.FinishedAt == nil {
		t.Fatalf("stored = %+v, want a failed, finished run", stored)
	}
}

func TestStartBackupFullWithoutTenant(t *testing.T) {
	client := testkit.New(t)
	driver := &fakeBackupDriver{path: "backups/full.dump"}

	run, err := platform.StartBackup(client.Context(), platform.BackupInput{}, driver)
	if err != nil {
		t.Fatal(err)
	}

	if run.Type != platformmodels.BackupTypeFull || run.SchoolID != nil {
		t.Fatalf("run = %+v, want a full platform backup", run)
	}
}

func TestStartBackupRejectsTypeMismatch(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	driver := &fakeBackupDriver{}

	if _, err := platform.StartBackup(ctx, platform.BackupInput{Type: platformmodels.BackupTypeFull}, driver); !isStatus(err, 422) {
		t.Fatalf("full backup with a school error = %v, want 422", err)
	}
	if _, err := platform.StartBackup(client.Context(), platform.BackupInput{Type: platformmodels.BackupTypeTenant}, driver); !isStatus(err, 422) {
		t.Fatalf("tenant backup without a school error = %v, want 422", err)
	}
	if _, err := platform.StartBackup(ctx, platform.BackupInput{Type: "partial"}, driver); !isStatus(err, 422) {
		t.Fatalf("invalid type error = %v, want 422", err)
	}
}

func TestStartBackupRejectsUnknownSchool(t *testing.T) {
	client := testkit.New(t)
	unknown := int64(999999)

	_, err := platform.StartBackup(client.Context(), platform.BackupInput{SchoolID: &unknown, Type: platformmodels.BackupTypeTenant}, &fakeBackupDriver{})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestStartBackupRequiresDriver(t *testing.T) {
	client := testkit.New(t)

	if _, err := platform.StartBackup(client.Context(), platform.BackupInput{}, nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestBackupRunsTenantScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := platform.StartBackup(ctxA, platform.BackupInput{}, &fakeBackupDriver{}); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.StartBackup(ctxB, platform.BackupInput{}, &fakeBackupDriver{}); err != nil {
		t.Fatal(err)
	}

	runs, err := platform.BackupRuns(ctxA)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].SchoolID == nil || *runs[0].SchoolID != schoolA.ID {
		t.Fatalf("runs = %+v, want only school A", runs)
	}
}

func TestBackupRunsPlatformScoped(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := platform.StartBackup(ctx, platform.BackupInput{}, &fakeBackupDriver{}); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.StartBackup(client.Context(), platform.BackupInput{}, &fakeBackupDriver{}); err != nil {
		t.Fatal(err)
	}

	runs, err := platform.BackupRuns(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].SchoolID != nil {
		t.Fatalf("runs = %+v, want only the platform run", runs)
	}
}

func TestManageBackupsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permittedContext(t, client, school, platform.PermissionBackupsManage)

	if allowed, err := auth.Can(ctx, policies.ManageBackups(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageBackups(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
