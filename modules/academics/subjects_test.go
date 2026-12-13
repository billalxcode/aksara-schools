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

func TestCreateSubject(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	grade := gradeLevel(t, ctx, "7", "Kelas 7")
	track := trackRow(t, ctx, "RPL")
	department := departmentRow(t, ctx, "Kurikulum")
	year := academicYear(t, ctx)
	curriculum := curriculumRow(t, ctx, year.ID, "Merdeka 2026")

	subject, err := academics.CreateSubject(ctx, academics.SubjectInput{
		Code:                 "MTK-7",
		Name:                 "Matematika",
		ShortName:            "MTK",
		CurriculumID:         &curriculum.ID,
		DepartmentID:         &department.ID,
		Type:                 academicsmodels.SubjectTypeCore,
		WeeklyPeriods:        4,
		RequiresDoublePeriod: true,
		Grades: []academics.SubjectGradeInput{
			{GradeLevelID: grade.ID},
			{GradeLevelID: grade.ID, TrackID: &track.ID},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if subject.Code != "MTK-7" || subject.WeeklyPeriods != 4 || !subject.RequiresDoublePeriod {
		t.Fatalf("subject = %+v, want the stored fields", subject)
	}
	if subject.CurriculumID == nil || *subject.CurriculumID != curriculum.ID {
		t.Fatalf("curriculum = %v, want %d", subject.CurriculumID, curriculum.ID)
	}

	rows, err := academics.Subjects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("subjects = %d, want 1", len(rows))
	}
}

func TestCreateSubjectValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	valid := academics.SubjectInput{
		Code:          "MTK-7",
		Name:          "Matematika",
		WeeklyPeriods: 4,
		Grades:        []academics.SubjectGradeInput{{GradeLevelID: grade.ID}},
	}
	long := make([]byte, 101)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]func(*academics.SubjectInput){
		"invalid code":    func(in *academics.SubjectInput) { in.Code = "MTK 7" },
		"empty name":      func(in *academics.SubjectInput) { in.Name = " " },
		"long name":       func(in *academics.SubjectInput) { in.Name = string(long) },
		"invalid type":    func(in *academics.SubjectInput) { in.Type = "exam" },
		"zero periods":    func(in *academics.SubjectInput) { in.WeeklyPeriods = 0 },
		"many periods":    func(in *academics.SubjectInput) { in.WeeklyPeriods = 41 },
		"invalid room":    func(in *academics.SubjectInput) { in.RoomType = "Lab IPA" },
		"no grades":       func(in *academics.SubjectInput) { in.Grades = nil },
		"long short name": func(in *academics.SubjectInput) { in.ShortName = string(long) },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := academics.CreateSubject(ctx, in); err == nil {
				t.Fatal("CreateSubject() accepted invalid input")
			}
		})
	}
}

func TestSubjectDuplicateCode(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	in := academics.SubjectInput{Code: "MTK-7", Name: "Matematika", WeeklyPeriods: 4, Grades: []academics.SubjectGradeInput{{GradeLevelID: grade.ID}}}
	if _, err := academics.CreateSubject(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := academics.CreateSubject(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestSubjectRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	gradeA := gradeLevel(t, ctxA, "7", "Kelas 7")
	trackA := trackRow(t, ctxA, "RPL")
	departmentA := departmentRow(t, ctxA, "Kurikulum")
	yearA := academicYear(t, ctxA)
	curriculumA := curriculumRow(t, ctxA, yearA.ID, "Merdeka")

	base := academics.SubjectInput{
		Code: "MTK", Name: "Matematika", WeeklyPeriods: 2,
		Grades: []academics.SubjectGradeInput{{GradeLevelID: gradeA.ID}},
	}

	cases := map[string]func(*academics.SubjectInput){
		"curriculum": func(in *academics.SubjectInput) { in.CurriculumID = &curriculumA.ID },
		"department": func(in *academics.SubjectInput) { in.DepartmentID = &departmentA.ID },
		"grade":      func(in *academics.SubjectInput) { in.Grades = []academics.SubjectGradeInput{{GradeLevelID: 999999}} },
		"track": func(in *academics.SubjectInput) {
			in.Grades = []academics.SubjectGradeInput{{GradeLevelID: gradeA.ID, TrackID: &trackA.ID}}
		},
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := base
			change(&in)

			// The track case uses A's track from B's context; the others use
			// A's rows from B's context too.
			if _, err := academics.CreateSubject(ctxB, in); !isStatus(err, 404) {
				t.Fatalf("error = %v, want 404", err)
			}
		})
	}
}

func TestSubjectDuplicateGradePair(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	grade := gradeLevel(t, ctx, "7", "Kelas 7")

	_, err := academics.CreateSubject(ctx, academics.SubjectInput{
		Code: "MTK", Name: "Matematika", WeeklyPeriods: 2,
		Grades: []academics.SubjectGradeInput{
			{GradeLevelID: grade.ID},
			{GradeLevelID: grade.ID},
		},
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSubjectsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)
	grade := gradeLevel(t, ctxA, "7", "Kelas 7")

	if _, err := academics.CreateSubject(ctxA, academics.SubjectInput{Code: "MTK", Name: "Matematika", WeeklyPeriods: 2, Grades: []academics.SubjectGradeInput{{GradeLevelID: grade.ID}}}); err != nil {
		t.Fatal(err)
	}

	rows, err := academics.Subjects(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("subjects = %+v, want none for school B", rows)
	}
}

func TestManageSubjectsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, academics.PermissionSubjectsManage)

	if allowed, err := auth.Can(ctx, policies.ManageSubjects(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageSubjects(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func gradeLevel(t *testing.T, ctx context.Context, code, name string) academicsmodels.GradeLevel {
	t.Helper()

	grade, err := academics.CreateGradeLevel(ctx, academics.GradeLevelInput{Code: code, Name: name, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}

	return *grade
}

func trackRow(t *testing.T, ctx context.Context, code string) academicsmodels.Track {
	t.Helper()

	track, err := academics.CreateTrack(ctx, academics.TrackInput{
		Code: code, Name: code, Level: academicsmodels.TrackLevelSMK, Type: academicsmodels.TrackTypeVocational,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *track
}

func departmentRow(t *testing.T, ctx context.Context, name string) academicsmodels.Department {
	t.Helper()

	department, err := academics.CreateDepartment(ctx, academics.DepartmentInput{Name: name})
	if err != nil {
		t.Fatal(err)
	}

	return *department
}

func curriculumRow(t *testing.T, ctx context.Context, yearID int64, name string) academicsmodels.Curriculum {
	t.Helper()

	curriculum, err := academics.CreateCurriculum(ctx, academics.CurriculumInput{AcademicYearID: yearID, Name: name})
	if err != nil {
		t.Fatal(err)
	}

	return *curriculum
}
