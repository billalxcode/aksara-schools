package academics_test

import (
	"testing"

	"go.laravel.com/auth"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestCreateClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: year.ID,
		GradeLevelID:   grade.ID,
		Section:        "A",
		Code:           "7A",
		Capacity:       32,
	})
	if err != nil {
		t.Fatal(err)
	}

	if class.DisplayName != "7A" {
		t.Fatalf("display name = %q, want 7A", class.DisplayName)
	}
	if class.Status != academicsmodels.StructureStatusActive {
		t.Fatalf("status = %q, want active", class.Status)
	}
}

func TestCreateClassWithTrack(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)
	grade := gradeLevel(t, ctx, "10", "Kelas 10")
	track := trackRow(t, ctx, "RPL")

	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: year.ID,
		GradeLevelID:   grade.ID,
		TrackID:        &track.ID,
		Section:        "A",
		Code:           "10-RPL-A",
		Capacity:       32,
	})
	if err != nil {
		t.Fatal(err)
	}

	if class.DisplayName != "10-RPL-A" {
		t.Fatalf("display name = %q, want 10-RPL-A", class.DisplayName)
	}
}

func TestCreateClassOverrideDisplayName(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: year.ID,
		GradeLevelID:   grade.ID,
		Section:        "A",
		Code:           "7A",
		DisplayName:    "  Tujuh A  ",
		Capacity:       32,
	})
	if err != nil {
		t.Fatal(err)
	}

	if class.DisplayName != "Tujuh A" {
		t.Fatalf("display name = %q, want the trimmed override", class.DisplayName)
	}
}

func TestClassValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	valid := academics.ClassInput{AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Code: "7A", Capacity: 32}
	cases := map[string]func(*academics.ClassInput){
		"invalid section": func(in *academics.ClassInput) { in.Section = "A B" },
		"invalid code":    func(in *academics.ClassInput) { in.Code = "7 A" },
		"zero capacity":   func(in *academics.ClassInput) { in.Capacity = 0 },
		"large capacity":  func(in *academics.ClassInput) { in.Capacity = 201 },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := academics.CreateClass(ctx, in); err == nil {
				t.Fatal("CreateClass() accepted invalid input")
			}
		})
	}
}

func TestClassDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	first := academics.ClassInput{AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Code: "7A", Capacity: 32}
	if _, err := academics.CreateClass(ctx, first); err != nil {
		t.Fatal(err)
	}

	second := first
	second.Section = "B"
	if _, err := academics.CreateClass(ctx, second); !isStatus(err, 422) {
		t.Fatalf("duplicate code error = %v, want 422", err)
	}
}

func TestClassDuplicateSection(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	first := academics.ClassInput{AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Code: "7A", Capacity: 32}
	if _, err := academics.CreateClass(ctx, first); err != nil {
		t.Fatal(err)
	}

	second := first
	second.Code = "7A-2"
	if _, err := academics.CreateClass(ctx, second); !isStatus(err, 422) {
		t.Fatalf("duplicate section error = %v, want 422", err)
	}
}

func TestClassSameSectionDifferentTrack(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year := academicYear(t, ctx)
	grade := gradeLevel(t, ctx, "10", "Kelas 10")
	track := trackRow(t, ctx, "RPL")

	base := academics.ClassInput{AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Capacity: 32}

	base.Code = "10-A"
	if _, err := academics.CreateClass(ctx, base); err != nil {
		t.Fatal(err)
	}

	tracked := base
	tracked.Code = "10-RPL-A"
	tracked.TrackID = &track.ID
	if _, err := academics.CreateClass(ctx, tracked); err != nil {
		t.Fatalf("same section with another track = %v, want it allowed", err)
	}
}

func TestClassRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	yearA := academicYear(t, ctxA)
	gradeA := gradeLevel(t, ctxA, "7", "Kelas 7")
	trackA := trackRow(t, ctxA, "RPL")

	base := academics.ClassInput{Section: "A", Code: "7A", Capacity: 32}

	yearCase := base
	yearCase.AcademicYearID = yearA.ID
	yearCase.GradeLevelID = gradeA.ID
	if _, err := academics.CreateClass(ctxB, yearCase); !isStatus(err, 404) {
		t.Fatalf("year error = %v, want 404", err)
	}

	gradeCase := base
	gradeCase.AcademicYearID = yearA.ID
	gradeCase.GradeLevelID = gradeA.ID
	_ = gradeCase
	yearB := academicYear(t, ctxB)
	gradeCase.AcademicYearID = yearB.ID
	if _, err := academics.CreateClass(ctxB, gradeCase); !isStatus(err, 404) {
		t.Fatalf("grade error = %v, want 404", err)
	}

	trackCase := base
	trackCase.AcademicYearID = yearB.ID
	trackCase.GradeLevelID = gradeLevel(t, ctxB, "7", "Kelas 7").ID
	trackCase.TrackID = &trackA.ID
	if _, err := academics.CreateClass(ctxB, trackCase); !isStatus(err, 404) {
		t.Fatalf("track error = %v, want 404", err)
	}
}

func TestClassesFiltersByYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	first := academicYear(t, ctx)
	second := secondAcademicYear(t, ctx)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	for i, year := range []academicsmodels.AcademicYear{first, second} {
		if _, err := academics.CreateClass(ctx, academics.ClassInput{
			AcademicYearID: year.ID,
			GradeLevelID:   grade.ID,
			Section:        "A",
			Code:           "7A-" + string(rune('1'+i)),
			Capacity:       32,
		}); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := academics.Classes(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].AcademicYearID != first.ID {
		t.Fatalf("rows = %+v, want only the first year", rows)
	}
}

func TestClassesAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	year := academicYear(t, ctxA)
	grade := gradeLevel(t, ctxA, "7", "Kelas 7")
	if _, err := academics.CreateClass(ctxA, academics.ClassInput{AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Code: "7A", Capacity: 32}); err != nil {
		t.Fatal(err)
	}

	rows, err := academics.Classes(ctxB, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("rows = %+v, want none for school B", rows)
	}
}

func TestManageClassesPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, academics.PermissionClassesManage)

	if allowed, err := auth.Can(ctx, policies.ManageClasses(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageClasses(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
