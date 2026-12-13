package learning_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/policies"
	testkit "app/tests"
)

func TestComputeSubjectAverage(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	first := publishedAssessment(t, f)
	second := publishedAssessment(t, f)

	if _, err := learning.RecordScore(f.ctx, first.ID, f.student.ID, numeric.MustParse("80"), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.RecordScore(f.ctx, second.ID, f.student.ID, numeric.MustParse("90"), nil); err != nil {
		t.Fatal(err)
	}

	average, ok, err := learning.ComputeSubjectAverage(f.ctx, f.student.ID, f.subject.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || !average.Equal(numeric.MustParse("85")) {
		t.Fatalf("average = (%s, %v), want (85, true)", average, ok)
	}
}

func TestComputeSubjectAverageWithoutScores(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	publishedAssessment(t, f)

	_, ok, err := learning.ComputeSubjectAverage(f.ctx, f.student.ID, f.subject.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("ok = true without any score")
	}
}

func TestComputeSubjectAverageFiltersTerm(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	first := termInYear(t, f, 1)
	second := termInYear(t, f, 2)
	firstAssessment := publishedAssessmentWithTerm(t, f, first.ID)
	secondAssessment := publishedAssessmentWithTerm(t, f, second.ID)

	if _, err := learning.RecordScore(f.ctx, firstAssessment.ID, f.student.ID, numeric.MustParse("100"), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.RecordScore(f.ctx, secondAssessment.ID, f.student.ID, numeric.MustParse("50"), nil); err != nil {
		t.Fatal(err)
	}

	average, ok, err := learning.ComputeSubjectAverage(f.ctx, f.student.ID, f.subject.ID, &first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || !average.Equal(numeric.MustParse("100")) {
		t.Fatalf("average = (%s, %v), want the first term only", average, ok)
	}

	average, ok, err = learning.ComputeSubjectAverage(f.ctx, f.student.ID, f.subject.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || !average.Equal(numeric.MustParse("75")) {
		t.Fatalf("average = (%s, %v), want 75 across both terms", average, ok)
	}
}

func TestSaveGradeEntry(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	entry, err := learning.SaveGradeEntry(f.ctx, learning.GradeInput{
		StudentID:    f.student.ID,
		SubjectID:    f.subject.ID,
		NumericScore: scorePtr(t, "88"),
		LetterGrade:  " B+ ",
		Competency:   "Mahir",
		Narrative:    "  Berkembang baik  ",
	})
	if err != nil {
		t.Fatal(err)
	}

	if entry.LetterGrade == nil || *entry.LetterGrade != "B+" {
		t.Fatalf("letter = %v, want B+", entry.LetterGrade)
	}
	if entry.Narrative == nil || *entry.Narrative != "Berkembang baik" {
		t.Fatalf("narrative = %v, want it trimmed", entry.Narrative)
	}
	if entry.Status != learningmodels.GradeStatusDraft {
		t.Fatalf("status = %q, want draft", entry.Status)
	}
}

func TestGradeEntryUpserts(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	in := learning.GradeInput{StudentID: f.student.ID, SubjectID: f.subject.ID, NumericScore: scorePtr(t, "70")}
	if _, err := learning.SaveGradeEntry(f.ctx, in); err != nil {
		t.Fatal(err)
	}

	in.NumericScore = scorePtr(t, "90")
	if _, err := learning.SaveGradeEntry(f.ctx, in); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[learningmodels.GradeEntry]().WhereEq("student_id", f.student.ID).Count(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}

	rows, err := learning.GradeEntries(f.ctx, f.student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].NumericScore == nil || !rows[0].NumericScore.Equal(numeric.MustParse("90")) {
		t.Fatalf("score = %v, want 90", rows[0].NumericScore)
	}
}

func TestGradeEntryValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	long := make([]byte, 2001)
	for i := range long {
		long[i] = 'a'
	}

	cases := map[string]learning.GradeInput{
		"all empty":       {StudentID: f.student.ID, SubjectID: f.subject.ID},
		"score above 100": {StudentID: f.student.ID, SubjectID: f.subject.ID, NumericScore: scorePtr(t, "101")},
		"score negative":  {StudentID: f.student.ID, SubjectID: f.subject.ID, NumericScore: scorePtr(t, "-1")},
		"long narrative":  {StudentID: f.student.ID, SubjectID: f.subject.ID, Narrative: string(long)},
		"long letter":     {StudentID: f.student.ID, SubjectID: f.subject.ID, LetterGrade: "ABCDEF"},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := learning.SaveGradeEntry(f.ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestGradeEntryIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)

	_, err := learning.SaveGradeEntry(f.ctx, learning.GradeInput{StudentID: other.student.ID, SubjectID: f.subject.ID, NumericScore: scorePtr(t, "80")})
	if !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestPublishGradeEntry(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	entry, err := learning.SaveGradeEntry(f.ctx, learning.GradeInput{StudentID: f.student.ID, SubjectID: f.subject.ID, NumericScore: scorePtr(t, "80")})
	if err != nil {
		t.Fatal(err)
	}

	published, err := learning.PublishGradeEntry(f.ctx, entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.GradeStatusPublished || published.PublishedAt == nil {
		t.Fatalf("entry = %+v, want published with a time", published)
	}

	if _, err := learning.PublishGradeEntry(f.ctx, entry.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestGradeEntriesFilterStudent(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	other, err := peopleStudent(t, f)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.SaveGradeEntry(f.ctx, learning.GradeInput{StudentID: f.student.ID, SubjectID: f.subject.ID, NumericScore: scorePtr(t, "80")}); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.SaveGradeEntry(f.ctx, learning.GradeInput{StudentID: other.ID, SubjectID: f.subject.ID, NumericScore: scorePtr(t, "70")}); err != nil {
		t.Fatal(err)
	}

	rows, err := learning.GradeEntries(f.ctx, f.student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].StudentID != f.student.ID {
		t.Fatalf("rows = %+v, want only the requested student", rows)
	}
}

func TestManageGradesPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	other := setupFixtures(t, client)
	ctx := permissionContext(t, client, f.school, learning.PermissionGradesManage)

	if allowed, err := auth.Can(ctx, policies.ManageGrades(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageGrades(&other.school)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func publishedAssessmentWithTerm(t *testing.T, f fixtures, termID int64) learningmodels.Assessment {
	t.Helper()

	assessment, err := learning.CreateAssessment(f.ctx, learning.AssessmentInput{
		ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID,
		TermID: &termID, Title: "UTS", MaxScore: numeric.MustParse("100"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.PublishAssessment(f.ctx, assessment.ID); err != nil {
		t.Fatal(err)
	}

	return *assessment
}

func termInYear(t *testing.T, f fixtures, sequence int) academicsmodels.Term {
	t.Helper()

	starts, ends := "2026-07-15", "2026-09-30"
	if sequence == 2 {
		starts, ends = "2026-10-01", "2026-12-20"
	}

	term, err := academics.CreateTerm(f.ctx, f.year.ID, academics.TermInput{
		Name: "Semester", Sequence: sequence, StartsOn: parseDate(t, starts), EndsOn: parseDate(t, ends),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *term
}

func scorePtr(t *testing.T, value string) *numeric.Decimal {
	t.Helper()

	score := numeric.MustParse(value)

	return &score
}

func peopleStudent(t *testing.T, f fixtures) (peoplemodels.Student, error) {
	t.Helper()

	student, err := people.CreateStudent(f.ctx, people.StudentInput{
		NIS: "2026777", Name: "Siswa Lain", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		return peoplemodels.Student{}, err
	}

	return *student, nil
}
