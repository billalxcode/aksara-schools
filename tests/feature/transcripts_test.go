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

func TestTranscriptPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/transcripts").
		AssertRedirect("/login")
}

func TestTranscriptIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/transcripts").
		AssertOK().
		AssertInertia("School/Admin/Academics/Transcripts/Index")
}

func TestTranscriptCanBeGeneratedAndPublished(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	class, subject, _, _ := scheduleFixtures(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	term := reportCardTerm(t, ctx, class.AcademicYearID)
	student := reportCardStudent(t, ctx, class.ID)
	if _, err := learning.SaveGradeEntry(ctx, learning.GradeInput{
		StudentID: student.ID, SubjectID: subject.ID, TermID: &term.ID, NumericScore: reportCardDecimal(t, "90"),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/transcripts/generate", url.Values{
			"student_id":       {itoa(student.ID)},
			"academic_year_id": {itoa(class.AcademicYearID)},
		}).
		AssertOK()

	transcript, err := model.Query[learningmodels.Transcript]().WhereEq("student_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/transcripts/"+itoa(transcript.ID)+"/publish", nil).
		AssertOK()

	published, err := model.Query[learningmodels.Transcript]().WhereEq("id", transcript.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.TranscriptStatusPublished || published.PublishedAt == nil {
		t.Fatalf("transcript = %+v, want published with a time", published)
	}
}

func TestTranscriptIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	class, _, _, _ := scheduleFixtures(t, client, first)
	ctx := platform.WithSchool(client.Context(), &first.school)

	student := reportCardStudent(t, ctx, class.ID)
	transcript, err := learning.GenerateTranscript(ctx, student.ID, class.AcademicYearID, nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/transcripts/"+itoa(transcript.ID)+"/publish", nil).
		AssertForbidden()
}
