package academics_test

import (
	"testing"

	"go.laravel.com/auth"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestSeedGradeLevels(t *testing.T) {
	cases := []struct {
		schoolType platformmodels.SchoolType
		want       int
		first      string
		last       string
	}{
		{platformmodels.SchoolTypeSD, 6, "Kelas 1", "Kelas 6"},
		{platformmodels.SchoolTypeSMP, 3, "Kelas 7", "Kelas 9"},
		{platformmodels.SchoolTypeSMA, 3, "Kelas 10", "Kelas 12"},
		{platformmodels.SchoolTypeSMK, 3, "Kelas 10", "Kelas 12"},
	}

	for _, tc := range cases {
		t.Run(string(tc.schoolType), func(t *testing.T) {
			client := testkit.New(t)
			school := client.Create(platformfactories.School, func(school *platformmodels.School) {
				school.SchoolType = tc.schoolType
			})
			ctx := platform.WithSchool(client.Context(), &school)

			seeded, err := academics.SeedGradeLevels(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if len(seeded) != tc.want {
				t.Fatalf("seeded = %d, want %d", len(seeded), tc.want)
			}
			if seeded[0].Name != tc.first || seeded[len(seeded)-1].Name != tc.last {
				t.Fatalf("grades = %q..%q, want %q..%q", seeded[0].Name, seeded[len(seeded)-1].Name, tc.first, tc.last)
			}
		})
	}
}

func TestSeedGradeLevelsIsIdempotent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School, func(school *platformmodels.School) {
		school.SchoolType = platformmodels.SchoolTypeSMP
	})
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := academics.SeedGradeLevels(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.SeedGradeLevels(ctx); err != nil {
		t.Fatal(err)
	}

	grades, err := academics.GradeLevels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(grades) != 3 {
		t.Fatalf("grades = %d, want 3 after seeding twice", len(grades))
	}
}

func TestSeedGradeLevelsRejectsUnknownType(t *testing.T) {
	client := testkit.New(t)
	fabricated := platformmodels.School{ID: 1, SchoolType: "universitas"}
	ctx := platform.WithSchool(client.Context(), &fabricated)

	if _, err := academics.SeedGradeLevels(ctx); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCreateGradeLevel(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, in := range []academics.GradeLevelInput{
		{Code: "2", Name: "Kelas Dua", Sequence: 2},
		{Code: "1", Name: "Kelas Satu", Sequence: 1},
	} {
		if _, err := academics.CreateGradeLevel(ctx, in); err != nil {
			t.Fatal(err)
		}
	}

	grades, err := academics.GradeLevels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(grades) != 2 || grades[0].Code != "1" || grades[1].Code != "2" {
		t.Fatalf("grades = %+v, want them ordered by sequence", grades)
	}
}

func TestGradeLevelDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := academics.GradeLevelInput{Code: "1", Name: "Kelas Satu"}
	if _, err := academics.CreateGradeLevel(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateGradeLevel(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCreateTrack(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	track, err := academics.CreateTrack(ctx, academics.TrackInput{
		Code:  "RPL",
		Name:  "Rekayasa Perangkat Lunak",
		Level: academicsmodels.TrackLevelSMK,
		Type:  academicsmodels.TrackTypeVocational,
	})
	if err != nil {
		t.Fatal(err)
	}
	if track.Code != "RPL" {
		t.Fatalf("track = %+v, want the stored code", track)
	}

	tracks, err := academics.Tracks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("tracks = %d, want 1", len(tracks))
	}
}

func TestTrackInvalidEnums(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := academics.TrackInput{Code: "IPA", Name: "IPA", Level: academicsmodels.TrackLevelSMA, Type: academicsmodels.TrackTypeScience}

	invalidLevel := valid
	invalidLevel.Level = "sd"
	if _, err := academics.CreateTrack(ctx, invalidLevel); !isStatus(err, 422) {
		t.Fatalf("invalid level error = %v, want 422", err)
	}

	invalidType := valid
	invalidType.Type = "arts"
	if _, err := academics.CreateTrack(ctx, invalidType); !isStatus(err, 422) {
		t.Fatalf("invalid type error = %v, want 422", err)
	}
}

func TestTrackDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := academics.TrackInput{Code: "IPA", Name: "IPA", Level: academicsmodels.TrackLevelSMA, Type: academicsmodels.TrackTypeScience}
	if _, err := academics.CreateTrack(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateTrack(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCreateDepartment(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	parent, err := academics.CreateDepartment(ctx, academics.DepartmentInput{Name: "Kurikulum"})
	if err != nil {
		t.Fatal(err)
	}
	child, err := academics.CreateDepartment(ctx, academics.DepartmentInput{Name: "Matematika", ParentID: &parent.ID})
	if err != nil {
		t.Fatal(err)
	}
	if child.ParentID == nil || *child.ParentID != parent.ID {
		t.Fatalf("child = %+v, want the parent", child)
	}

	departments, err := academics.Departments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(departments) != 2 {
		t.Fatalf("departments = %d, want 2", len(departments))
	}
}

func TestDepartmentParentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	parent, err := academics.CreateDepartment(ctxA, academics.DepartmentInput{Name: "Kurikulum"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := academics.CreateDepartment(ctxB, academics.DepartmentInput{Name: "Matematika", ParentID: &parent.ID}); !isStatus(err, 404) {
		t.Fatalf("cross-school parent error = %v, want 404", err)
	}
}

func TestDepartmentDuplicateName(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	if _, err := academics.CreateDepartment(ctx, academics.DepartmentInput{Name: "Kurikulum"}); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateDepartment(ctx, academics.DepartmentInput{Name: "Kurikulum"}); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestStructureIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := academics.CreateGradeLevel(ctxA, academics.GradeLevelInput{Code: "1", Name: "Kelas Satu"}); err != nil {
		t.Fatal(err)
	}

	grades, err := academics.GradeLevels(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(grades) != 0 {
		t.Fatalf("grades = %+v, want none for school B", grades)
	}
}

func TestManageSchoolStructurePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, academics.PermissionStructureManage)

	if allowed, err := auth.Can(ctx, policies.ManageSchoolStructure(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageSchoolStructure(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
