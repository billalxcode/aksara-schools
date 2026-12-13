package learning_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/numeric"

	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/policies"
	testkit "app/tests"
)

func TestGenerateTranscript(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	gradeFor(t, f, f.subject.ID, term.ID, "88")

	transcript, err := learning.GenerateTranscript(f.ctx, f.student.ID, f.year.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if transcript.AcademicYearID != f.year.ID || transcript.Status != learningmodels.TranscriptStatusDraft {
		t.Fatalf("transcript = %+v, want a draft for the year", transcript)
	}

	detail, err := learning.Transcript(f.ctx, f.student.ID, f.year.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Lines) != 1 {
		t.Fatalf("lines = %d, want 1", len(detail.Lines))
	}
	if detail.Lines[0].NumericScore == nil || !detail.Lines[0].NumericScore.Equal(numeric.MustParse("88")) {
		t.Fatalf("score = %v, want 88", detail.Lines[0].NumericScore)
	}
}

func TestGenerateTranscriptRequiresEnrollment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	outsider, err := people.CreateStudent(f.ctx, people.StudentInput{
		NIS: "2026999", Name: "Siswa Lain", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.GenerateTranscript(f.ctx, outsider.ID, f.year.ID, nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestGenerateAggregatesTerms(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	first := termInYear(t, f, 1)
	second := termInYear(t, f, 2)
	gradeFor(t, f, f.subject.ID, first.ID, "80")
	gradeFor(t, f, f.subject.ID, second.ID, "90")

	if _, err := learning.GenerateTranscript(f.ctx, f.student.ID, f.year.ID, nil); err != nil {
		t.Fatal(err)
	}

	detail, err := learning.Transcript(f.ctx, f.student.ID, f.year.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Lines) != 1 {
		t.Fatalf("lines = %d, want one aggregated subject", len(detail.Lines))
	}
	if !detail.Lines[0].NumericScore.Equal(numeric.MustParse("85")) {
		t.Fatalf("score = %v, want the 85 average", detail.Lines[0].NumericScore)
	}
}

func TestRegenerateTranscriptReplacesLines(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	gradeFor(t, f, f.subject.ID, term.ID, "80")

	transcript, err := learning.GenerateTranscript(f.ctx, f.student.ID, f.year.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	second := subjectRow(t, f)
	gradeFor(t, f, second.ID, term.ID, "90")

	if _, err := learning.GenerateTranscript(f.ctx, f.student.ID, f.year.ID, nil); err != nil {
		t.Fatal(err)
	}

	detail, err := learning.Transcript(f.ctx, f.student.ID, f.year.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.ID != transcript.ID {
		t.Fatalf("transcript = %d, want the same row %d", detail.ID, transcript.ID)
	}
	if len(detail.Lines) != 2 {
		t.Fatalf("lines = %d, want 2 after regeneration", len(detail.Lines))
	}
}

func TestRegenerateTranscriptPublishedFails(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	gradeFor(t, f, f.subject.ID, term.ID, "80")

	transcript, err := learning.GenerateTranscript(f.ctx, f.student.ID, f.year.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.PublishTranscript(f.ctx, transcript.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := learning.GenerateTranscript(f.ctx, f.student.ID, f.year.ID, nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPublishTranscript(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	gradeFor(t, f, f.subject.ID, term.ID, "80")

	transcript, err := learning.GenerateTranscript(f.ctx, f.student.ID, f.year.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	published, err := learning.PublishTranscript(f.ctx, transcript.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.TranscriptStatusPublished || published.PublishedAt == nil {
		t.Fatalf("transcript = %+v, want published with a time", published)
	}

	if _, err := learning.PublishTranscript(f.ctx, transcript.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestTranscriptIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)

	if _, err := learning.GenerateTranscript(other.ctx, other.student.ID, other.year.ID, nil); err != nil {
		t.Fatal(err)
	}

	if _, err := learning.Transcript(f.ctx, other.student.ID, other.year.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestTranscriptsFilterStudent(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	second, err := people.CreateStudent(f.ctx, people.StudentInput{
		NIS: "2026777", Name: "Siswa Lain", Gender: peoplemodels.GenderFemale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(f.ctx, second.ID, f.class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	for _, studentID := range []int64{f.student.ID, second.ID} {
		if _, err := learning.GenerateTranscript(f.ctx, studentID, f.year.ID, nil); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := learning.Transcripts(f.ctx, f.student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].StudentID != f.student.ID {
		t.Fatalf("rows = %+v, want only the requested student", rows)
	}
}

func TestManageTranscriptsPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	other := setupFixtures(t, client)
	ctx := permissionContext(t, client, f.school, learning.PermissionTranscriptsManage)

	if allowed, err := auth.Can(ctx, policies.ManageTranscripts(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageTranscripts(&other.school)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}
