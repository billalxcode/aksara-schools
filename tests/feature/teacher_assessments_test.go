package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/academics"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestTeacherAssessmentsRender(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	newTeacherPortalFixture(t, client, tenant)

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher/assessments").
		AssertOK().
		AssertInertia("Teacher/Assessments/Index").
		AssertProp("stats.assessments", 0)
}

func TestTeacherAssessmentCanBeCreatedPublishedAndScored(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/assessments", url.Values{
			"class_id":   {itoa(fixture.class.ID)},
			"subject_id": {itoa(fixture.subject.ID)},
			"title":      {"Ulangan 1"},
			"type":       {"formative"},
			"max_score":  {"100"},
		}).
		AssertOK()

	assessment, err := model.Query[learningmodels.Assessment]().WhereEq("teacher_id", fixture.teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/assessments/"+itoa(assessment.ID)+"/publish", nil).
		AssertOK()

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/assessments/"+itoa(assessment.ID)+"/scores", url.Values{
			fmt.Sprintf("scores[%d]", fixture.student.ID): {"85"},
		}).
		AssertOK()

	score, err := model.Query[learningmodels.AssessmentScore]().WhereEq("assessment_id", assessment.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if score.Score == nil || score.Score.String() != "85.00" {
		t.Fatalf("score = %v, want 85.00", score.Score)
	}
}

func TestTeacherAssessmentRejectsUnTaughtClass(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	other, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: fixture.class.AcademicYearID,
		GradeLevelID:   fixture.class.GradeLevelID,
		Section:        "B",
		Code:           "7B",
		Capacity:       32,
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).WithoutRedirects().
		Post("https://demo.example.com/teacher/assessments", url.Values{
			"class_id":   {itoa(other.ID)},
			"subject_id": {itoa(fixture.subject.ID)},
			"title":      {"Ulangan"},
			"type":       {"formative"},
			"max_score":  {"100"},
		}).
		AssertStatus(302)
}

func TestTeacherCannotScoreAnotherTeachersAssessment(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	otherTeacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "T-002", Name: "Guru Lain", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}
	assessment, err := learning.CreateAssessment(ctx, learning.AssessmentInput{
		ClassID: fixture.class.ID, SubjectID: fixture.subject.ID, TeacherID: otherTeacher.ID,
		Title: "Ulangan Guru Lain", MaxScore: numeric.MustParse("100"),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/assessments/"+itoa(assessment.ID)+"/scores", url.Values{
			fmt.Sprintf("scores[%d]", fixture.student.ID): {"85"},
		}).
		AssertNotFound()
}
