package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestAssessmentPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/assessments").
		AssertRedirect("/login")
}

func TestAssessmentIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/assessments").
		AssertOK().
		AssertInertia("School/Admin/Academics/Assessments/Index").
		AssertProp("stats.assessments", 0)
}

func TestAssessmentCanBeCreated(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	class, subject, teacher, _ := scheduleFixtures(t, client, tenant)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/assessments", url.Values{
			"class_id":   {itoa(class.ID)},
			"subject_id": {itoa(subject.ID)},
			"teacher_id": {itoa(teacher.ID)},
			"title":      {"Ulangan 1"},
			"type":       {"formative"},
			"max_score":  {"100"},
		}).
		AssertOK().
		AssertInertia("School/Admin/Academics/Assessments/Index")
}

func TestScoresCanBeSavedAndPublished(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	class, subject, teacher, _ := scheduleFixtures(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: "2026001", Name: "Siti", Gender: peoplemodels.GenderFemale, DateOfBirth: featureDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, student.ID, class.ID, people.EnrollmentInput{StartedOn: featureDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	assessment, err := learning.CreateAssessment(ctx, learning.AssessmentInput{
		ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID,
		Title: "Ulangan 1", MaxScore: featureDecimal(t, "100"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.PublishAssessment(ctx, assessment.ID); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/assessments/"+itoa(assessment.ID)+"/scores", url.Values{
			fmt.Sprintf("scores[%d]", student.ID): {"85"},
		}).
		AssertOK()

	score, err := model.Query[learningmodels.AssessmentScore]().WhereEq("assessment_id", assessment.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if score.Score == nil || !score.Score.Equal(featureDecimal(t, "85")) {
		t.Fatalf("score = %v, want 85", score.Score)
	}
}

func TestAssessmentIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	class, subject, teacher, _ := scheduleFixtures(t, client, first)
	ctx := platform.WithSchool(client.Context(), &first.school)

	assessment, err := learning.CreateAssessment(ctx, learning.AssessmentInput{
		ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID,
		Title: "Ulangan 1", MaxScore: featureDecimal(t, "100"),
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/assessments/"+itoa(assessment.ID)+"/publish", nil).
		AssertForbidden()
}

func featureDecimal(t *testing.T, value string) numeric.Decimal {
	t.Helper()

	parsed, err := numeric.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}
