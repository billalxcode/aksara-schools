package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestTeacherAssignmentsRender(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	newTeacherPortalFixture(t, client, tenant)

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher/assignments").
		AssertOK().
		AssertInertia("Teacher/Assignments/Index").
		AssertProp("stats.assignments", 0)
}

func TestTeacherAssignmentCanBeCreatedPublishedAndGraded(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	fixture := newTeacherPortalFixture(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/assignments", url.Values{
			"class_id":   {itoa(fixture.class.ID)},
			"subject_id": {itoa(fixture.subject.ID)},
			"title":      {"Tugas 1"},
			"due_at":     {"2026-12-31T15:00"},
			"max_score":  {"100"},
		}).
		AssertOK()

	assignment, err := model.Query[learningmodels.Assignment]().WhereEq("teacher_id", fixture.teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if assignment.Status != learningmodels.AssignmentStatusDraft {
		t.Fatalf("status = %q, want draft", assignment.Status)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/assignments/"+itoa(assignment.ID)+"/publish", nil).
		AssertOK()

	submission, err := learning.SubmitAssignment(ctx, learning.SubmissionInput{
		AssignmentID: assignment.ID,
		StudentID:    fixture.student.ID,
		Content:      "Jawaban saya",
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/teacher/assignments/"+itoa(assignment.ID)+"/submissions/"+itoa(submission.ID)+"/grade", url.Values{
			"score": {"90"}, "feedback": {"Bagus"},
		}).
		AssertOK()

	graded, err := model.Query[learningmodels.AssignmentSubmission]().WhereEq("id", submission.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if graded.Status != learningmodels.SubmissionStatusGraded || graded.Score == nil {
		t.Fatalf("submission = %+v, want graded with a score", graded)
	}
}
