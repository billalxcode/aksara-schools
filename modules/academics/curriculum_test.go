package academics_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateCurriculum(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	row, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{
		AcademicYearID: year.ID,
		Name:           "  Kurikulum Merdeka  ",
	})
	if err != nil {
		t.Fatal(err)
	}

	if row.Name != "Kurikulum Merdeka" || row.Type != academicsmodels.CurriculumTypeMerdeka {
		t.Fatalf("curriculum = %+v, want the trimmed name and merdeka default", row)
	}
	if row.Status != academicsmodels.CurriculumStatusDraft {
		t.Fatalf("status = %q, want draft", row.Status)
	}

	rows, err := academics.Curricula(ctx, year.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("curricula = %d, want 1", len(rows))
	}
}

func TestCurriculumValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	long := make([]byte, 101)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]academics.CurriculumInput{
		"empty name":   {AcademicYearID: year.ID},
		"long name":    {AcademicYearID: year.ID, Name: string(long)},
		"invalid type": {AcademicYearID: year.ID, Name: "Kurikulum", Type: "cambridge"},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := academics.CreateCurriculum(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestCurriculumYearIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	year := academicYear(t, ctxA)

	if _, err := academics.CreateCurriculum(ctxB, academics.CurriculumInput{AcademicYearID: year.ID, Name: "Kurikulum"}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestCurriculumDuplicateName(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	in := academics.CurriculumInput{AcademicYearID: year.ID, Name: "Kurikulum Merdeka"}
	if _, err := academics.CreateCurriculum(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateCurriculum(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestSameNameInAnotherYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := academicYear(t, ctx)
	second := secondAcademicYear(t, ctx)

	in := academics.CurriculumInput{Name: "Kurikulum Merdeka"}
	in.AcademicYearID = first.ID
	if _, err := academics.CreateCurriculum(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.AcademicYearID = second.ID
	if _, err := academics.CreateCurriculum(ctx, in); err != nil {
		t.Fatalf("same name in another year = %v, want it allowed", err)
	}
}

func TestPublishAndArchive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	row, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: year.ID, Name: "Kurikulum"})
	if err != nil {
		t.Fatal(err)
	}

	published, err := academics.PublishCurriculum(ctx, row.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != academicsmodels.CurriculumStatusPublished {
		t.Fatalf("status = %q, want published", published.Status)
	}

	archived, err := academics.ArchiveCurriculum(ctx, row.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.Status != academicsmodels.CurriculumStatusArchived {
		t.Fatalf("status = %q, want archived", archived.Status)
	}
}

func TestPublishTwice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	row, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: year.ID, Name: "Kurikulum"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := academics.PublishCurriculum(ctx, row.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.PublishCurriculum(ctx, row.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestArchiveTwice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)

	row, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: year.ID, Name: "Kurikulum"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := academics.ArchiveCurriculum(ctx, row.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.ArchiveCurriculum(ctx, row.ID); !isStatus(err, 422) {
		t.Fatalf("second archive error = %v, want 422", err)
	}
}

func TestCopyCurriculumToYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	source := academicYear(t, ctx)
	target := secondAcademicYear(t, ctx)

	row, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: source.ID, Name: "Kurikulum Merdeka"})
	if err != nil {
		t.Fatal(err)
	}

	copied, err := academics.CopyCurriculumToYear(ctx, row.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}

	if copied.AcademicYearID != target.ID || copied.SourceTemplateID == nil || *copied.SourceTemplateID != row.ID {
		t.Fatalf("copied = %+v, want a draft in the target year linked to the source", copied)
	}
	if copied.Status != academicsmodels.CurriculumStatusDraft || copied.Name != row.Name {
		t.Fatalf("copied = %+v, want a draft with the same name", copied)
	}
}

func TestCopyRejectsDuplicateName(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	source := academicYear(t, ctx)
	target := secondAcademicYear(t, ctx)

	row, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: source.ID, Name: "Kurikulum Merdeka"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: target.ID, Name: "Kurikulum Merdeka"}); err != nil {
		t.Fatal(err)
	}

	if _, err := academics.CopyCurriculumToYear(ctx, row.ID, target.ID); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCurriculaFiltersByYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := academicYear(t, ctx)
	second := secondAcademicYear(t, ctx)

	if _, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: first.ID, Name: "Satu"}); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: second.ID, Name: "Dua"}); err != nil {
		t.Fatal(err)
	}

	rows, err := academics.Curricula(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Name != "Satu" {
		t.Fatalf("rows = %+v, want only the first year's curriculum", rows)
	}
}

func TestManageCurriculumPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, academics.PermissionCurriculumManage)

	if allowed, err := auth.Can(ctx, policies.ManageCurriculum(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageCurriculum(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func secondAcademicYear(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label:    "2027/2028",
		StartsOn: mustDate(t, "2027-07-01"),
		EndsOn:   mustDate(t, "2028-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}
