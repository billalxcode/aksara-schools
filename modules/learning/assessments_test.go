package learning_test

import (
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	corefactories "app/database/factories"
	"app/modules/academics"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateAssessmentCategory(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	category, err := learning.CreateAssessmentCategory(f.ctx, learning.CategoryInput{Code: "uts", Name: "Ujian Tengah Semester"})
	if err != nil {
		t.Fatal(err)
	}
	if category.Code != "uts" {
		t.Fatalf("category = %+v, want the stored code", category)
	}

	categories, err := learning.AssessmentCategories(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(categories) != 1 {
		t.Fatalf("categories = %d, want 1", len(categories))
	}
}

func TestCategoryValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	for _, in := range []learning.CategoryInput{
		{Code: "UTS", Name: "Ujian"},
		{Code: "uts", Name: " "},
	} {
		if _, err := learning.CreateAssessmentCategory(f.ctx, in); !isStatus(err, 422) {
			t.Errorf("CreateAssessmentCategory(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestCategoryDuplicate(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	in := learning.CategoryInput{Code: "uts", Name: "Ujian"}
	if _, err := learning.CreateAssessmentCategory(f.ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.CreateAssessmentCategory(f.ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestCreateAssessment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	category := categoryIn(t, f)

	assessment, err := learning.CreateAssessment(f.ctx, learning.AssessmentInput{
		ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID,
		CategoryID: &category.ID, Title: "  UTS Matematika  ", MaxScore: numeric.MustParse("100"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if assessment.Title != "UTS Matematika" || assessment.Type != learningmodels.AssessmentFormative {
		t.Fatalf("assessment = %+v, want trimmed title and formative default", assessment)
	}
	if assessment.Status != learningmodels.AssessmentStatusDraft {
		t.Fatalf("status = %q, want draft", assessment.Status)
	}
}

func TestAssessmentValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	valid := learning.AssessmentInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "UTS", MaxScore: numeric.MustParse("100")}
	cases := map[string]func(*learning.AssessmentInput){
		"empty title":  func(in *learning.AssessmentInput) { in.Title = " " },
		"invalid type": func(in *learning.AssessmentInput) { in.Type = "oral" },
		"zero score":   func(in *learning.AssessmentInput) { in.MaxScore = numeric.MustParse("0") },
		"huge score":   func(in *learning.AssessmentInput) { in.MaxScore = numeric.MustParse("10000") },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := learning.CreateAssessment(f.ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestAssessmentRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	category := categoryIn(t, other)

	base := learning.AssessmentInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "UTS", MaxScore: numeric.MustParse("100")}
	cases := map[string]func(*learning.AssessmentInput){
		"class":    func(in *learning.AssessmentInput) { in.ClassID = other.class.ID },
		"subject":  func(in *learning.AssessmentInput) { in.SubjectID = other.subject.ID },
		"teacher":  func(in *learning.AssessmentInput) { in.TeacherID = other.teacher.ID },
		"category": func(in *learning.AssessmentInput) { in.CategoryID = &category.ID },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := base
			change(&in)

			if _, err := learning.CreateAssessment(f.ctx, in); !isStatus(err, 404) {
				t.Fatalf("error = %v, want 404", err)
			}
		})
	}
}

func TestAssessmentRejectsInactiveTeacher(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	if _, err := people.SetTeacherStatus(f.ctx, f.teacher.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	_, err := learning.CreateAssessment(f.ctx, learning.AssessmentInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "UTS", MaxScore: numeric.MustParse("100")})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssessmentTermFromAnotherYear(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	next, err := academics.CreateAcademicYear(f.ctx, academics.AcademicYearInput{
		Label: "2027/2028", StartsOn: parseDate(t, "2027-07-01"), EndsOn: parseDate(t, "2028-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}
	term, err := academics.CreateTerm(f.ctx, next.ID, academics.TermInput{
		Name: "Semester Ganjil", Sequence: 1, StartsOn: parseDate(t, "2027-07-15"), EndsOn: parseDate(t, "2027-12-20"),
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = learning.CreateAssessment(f.ctx, learning.AssessmentInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, TermID: &term.ID, Title: "UTS", MaxScore: numeric.MustParse("100")})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPublishAssessment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assessment := assessmentIn(t, f)

	published, err := learning.PublishAssessment(f.ctx, assessment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.AssessmentStatusPublished {
		t.Fatalf("status = %q, want published", published.Status)
	}

	if _, err := learning.PublishAssessment(f.ctx, assessment.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestRecordScore(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assessment := publishedAssessment(t, f)
	grader := client.Create(corefactories.User)

	score, err := learning.RecordScore(f.ctx, assessment.ID, f.student.ID, numeric.MustParse("85.5"), &grader.ID)
	if err != nil {
		t.Fatal(err)
	}

	if score.Score == nil || !score.Score.Equal(numeric.MustParse("85.5")) {
		t.Fatalf("score = %v, want 85.5", score.Score)
	}
	if score.GradedAt == nil || score.GradedBy == nil {
		t.Fatalf("score = %+v, want grading metadata", score)
	}
}

func TestScoreRequiresPublished(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assessment := assessmentIn(t, f)

	if _, err := learning.RecordScore(f.ctx, assessment.ID, f.student.ID, numeric.MustParse("80"), nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestScoreRequiresEnrollment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assessment := publishedAssessment(t, f)

	outsider, err := people.CreateStudent(f.ctx, people.StudentInput{NIS: "2026999", Name: "Lain", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.RecordScore(f.ctx, assessment.ID, outsider.ID, numeric.MustParse("80"), nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestScoreAboveMax(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assessment := publishedAssessment(t, f)

	if _, err := learning.RecordScore(f.ctx, assessment.ID, f.student.ID, numeric.MustParse("100.01"), nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestScoreUpserts(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assessment := publishedAssessment(t, f)

	if _, err := learning.RecordScore(f.ctx, assessment.ID, f.student.ID, numeric.MustParse("70"), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.RecordScore(f.ctx, assessment.ID, f.student.ID, numeric.MustParse("90"), nil); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[learningmodels.AssessmentScore]().WhereEq("assessment_id", assessment.ID).Count(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}

	rows, err := learning.Scores(f.ctx, assessment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Score == nil || !rows[0].Score.Equal(numeric.MustParse("90")) {
		t.Fatalf("score = %v, want the updated 90", rows[0].Score)
	}
}

func TestScoreIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	assessment := publishedAssessment(t, other)

	if _, err := learning.RecordScore(f.ctx, assessment.ID, f.student.ID, numeric.MustParse("80"), nil); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestAssessmentsFilterClass(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	first := assessmentIn(t, f)

	otherClass, err := academics.CreateClass(f.ctx, academics.ClassInput{AcademicYearID: f.year.ID, GradeLevelID: f.grade.ID, Section: "B", Code: "7B", Capacity: 32})
	if err != nil {
		t.Fatal(err)
	}
	in := learning.AssessmentInput{ClassID: otherClass.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "UTS B", MaxScore: numeric.MustParse("100")}
	second, err := learning.CreateAssessment(f.ctx, in)
	if err != nil {
		t.Fatal(err)
	}

	rows, err := learning.Assessments(f.ctx, f.class.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ID != first.ID {
		t.Fatalf("rows = %+v, want only the first class", rows)
	}
	if second.ClassID != otherClass.ID {
		t.Fatalf("second = %+v, want the other class", second)
	}
}

func TestManageAssessmentsPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	other := setupFixtures(t, client)
	ctx := permissionContext(t, client, f.school, learning.PermissionAssessmentsManage)

	if allowed, err := auth.Can(ctx, policies.ManageAssessments(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageAssessments(&other.school)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func categoryIn(t *testing.T, f fixtures) learningmodels.AssessmentCategory {
	t.Helper()

	category, err := learning.CreateAssessmentCategory(f.ctx, learning.CategoryInput{Code: "uts", Name: "Ujian Tengah Semester"})
	if err != nil {
		t.Fatal(err)
	}

	return *category
}

func assessmentIn(t *testing.T, f fixtures) learningmodels.Assessment {
	t.Helper()

	assessment, err := learning.CreateAssessment(f.ctx, learning.AssessmentInput{
		ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID,
		Title: "UTS", MaxScore: numeric.MustParse("100"), ScheduledAt: ptr(time.Now().UTC()),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *assessment
}

func publishedAssessment(t *testing.T, f fixtures) learningmodels.Assessment {
	t.Helper()

	assessment := assessmentIn(t, f)
	if _, err := learning.PublishAssessment(f.ctx, assessment.ID); err != nil {
		t.Fatal(err)
	}

	return assessment
}
