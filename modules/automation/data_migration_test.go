package automation_test

import (
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	"app/modules/automation"
	automationmodels "app/modules/automation/models"
	"app/modules/documents"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestStartDataMigration(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	run, err := automation.StartDataMigration(ctx, automation.DataMigrationInput{
		SourceSystem: "  SIS Lama  ",
		Mapping:      map[string]string{" nama ": " name "},
	})
	if err != nil {
		t.Fatal(err)
	}

	if run.SourceSystem != "SIS Lama" || run.Status != automationmodels.DataMigrationRunning || run.StartedAt == nil {
		t.Fatalf("run = %+v, want a running trimmed migration", run)
	}
	if run.Mapping == nil || run.Mapping.V["nama"] != "name" {
		t.Fatalf("mapping = %+v, want the trimmed mapping", run.Mapping)
	}
}

func TestStartValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	large := make(map[string]string, 201)
	for i := 0; i < 201; i++ {
		large[strings.Repeat("k", i%90+1)+string(rune('a'+i%26))] = "v"
	}

	cases := []automation.DataMigrationInput{
		{SourceSystem: " "},
		{SourceSystem: strings.Repeat("a", 101)},
		{SourceSystem: "SIS", Mapping: large},
	}
	for _, in := range cases {
		if _, err := automation.StartDataMigration(ctx, in); !isErrorStatus(err, 422) {
			t.Errorf("StartDataMigration(%+v) error = %v, want 422", in.SourceSystem, err)
		}
	}
}

func TestSourceFileIsSchoolScoped(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	file, err := documents.StoreFile(ctxA, documents.FileInput{OriginalName: "migrasi.csv", MimeType: "text/csv", Content: []byte("a,b")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := automation.StartDataMigration(ctxB, automation.DataMigrationInput{SourceSystem: "SIS", SourceFileID: &file.ID}); !isErrorStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCompleteDataMigration(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run, err := automation.StartDataMigration(ctx, automation.DataMigrationInput{SourceSystem: "SIS"})
	if err != nil {
		t.Fatal(err)
	}

	completed, err := automation.CompleteDataMigration(ctx, run.ID, map[string]int{"imported": 10, "failed": 2})
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != automationmodels.DataMigrationCompleted || completed.FinishedAt == nil {
		t.Fatalf("run = %+v, want completed with a time", completed)
	}
	if completed.Counts == nil || completed.Counts.V["imported"] != 10 {
		t.Fatalf("counts = %+v, want the stored counts", completed.Counts)
	}

	if _, err := automation.CompleteDataMigration(ctx, run.ID, nil); !isErrorStatus(err, 422) {
		t.Fatalf("second complete error = %v, want 422", err)
	}
}

func TestFailDataMigration(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run, err := automation.StartDataMigration(ctx, automation.DataMigrationInput{SourceSystem: "SIS"})
	if err != nil {
		t.Fatal(err)
	}

	failed, err := automation.FailDataMigration(ctx, run.ID, "  format salah  ")
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != automationmodels.DataMigrationFailed || failed.Error == nil || *failed.Error != "format salah" {
		t.Fatalf("run = %+v, want failed with the trimmed error", failed)
	}

	if _, err := automation.FailDataMigration(ctx, run.ID, "lagi"); !isErrorStatus(err, 422) {
		t.Fatalf("second fail error = %v, want 422", err)
	}
}

func TestCompleteValidatesCounts(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	run, err := automation.StartDataMigration(ctx, automation.DataMigrationInput{SourceSystem: "SIS"})
	if err != nil {
		t.Fatal(err)
	}

	large := make(map[string]int, 51)
	for i := 0; i < 51; i++ {
		large[strings.Repeat("k", 1)+string(rune('a'+i%26))+string(rune('a'+i/26))] = i
	}

	cases := []map[string]int{
		{"Imported": 1},
		{"imported": -1},
		{"imported": 1_000_000_001},
		large,
	}
	for _, counts := range cases {
		if _, err := automation.CompleteDataMigration(ctx, run.ID, counts); !isErrorStatus(err, 422) {
			t.Errorf("counts %+v error = %v, want 422", counts, err)
		}
	}
}

func TestMigrationIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	run, err := automation.StartDataMigration(ctxA, automation.DataMigrationInput{SourceSystem: "SIS"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := automation.CompleteDataMigration(ctxB, run.ID, nil); !isErrorStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestDataMigrationRunsList(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	var lastID int64
	for range 2 {
		run, err := automation.StartDataMigration(ctxA, automation.DataMigrationInput{SourceSystem: "SIS"})
		if err != nil {
			t.Fatal(err)
		}
		lastID = run.ID
	}
	if _, err := automation.StartDataMigration(ctxB, automation.DataMigrationInput{SourceSystem: "SIS"}); err != nil {
		t.Fatal(err)
	}

	rows, err := automation.DataMigrationRuns(ctxA)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ID != lastID {
		t.Fatalf("rows = %+v, want two newest-first runs", rows)
	}

	other, err := automation.DataMigrationRuns(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(other) != 1 {
		t.Fatalf("other = %d, want 1", len(other))
	}
}

func TestViewDataMigrationPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := jobRunPermissionContext(t, client, school, automation.PermissionDataMigrationView)

	if allowed, err := auth.Can(ctx, policies.ViewDataMigration(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ViewDataMigration(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func TestManageDataMigrationPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := jobRunPermissionContext(t, client, school, automation.PermissionDataMigrationManage)

	if allowed, err := auth.Can(ctx, policies.ManageDataMigration(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
}
