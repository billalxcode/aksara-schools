package learning_test

import (
	"testing"

	"go.laravel.com/auth"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/policies"
	testkit "app/tests"
)

func TestGenerateReportCard(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	gradeFor(t, f, f.subject.ID, term.ID, "88")

	card, err := learning.GenerateReportCard(f.ctx, f.student.ID, term.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	if card.ClassID != f.class.ID || card.AcademicYearID != f.year.ID || card.TermID != term.ID {
		t.Fatalf("card = %+v, want the enrollment's class and the term's year", card)
	}
	if card.Status != learningmodels.ReportCardStatusDraft {
		t.Fatalf("status = %q, want draft", card.Status)
	}

	detail, err := learning.ReportCard(f.ctx, f.student.ID, term.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Lines) != 1 || detail.Lines[0].SubjectID != f.subject.ID {
		t.Fatalf("lines = %+v, want one line for the subject", detail.Lines)
	}
	if detail.Lines[0].NumericScore == nil {
		t.Fatal("the line has no score")
	}
}

func TestGenerateRequiresEnrollment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	outsider, err := people.CreateStudent(f.ctx, people.StudentInput{
		NIS: "2026999", Name: "Siswa Lain", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.GenerateReportCard(f.ctx, outsider.ID, term.ID, nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestGenerateCopiesGradeLines(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	second := subjectRow(t, f)
	gradeFor(t, f, f.subject.ID, term.ID, "80")
	gradeFor(t, f, second.ID, term.ID, "90")

	if _, err := learning.GenerateReportCard(f.ctx, f.student.ID, term.ID, nil); err != nil {
		t.Fatal(err)
	}

	detail, err := learning.ReportCard(f.ctx, f.student.ID, term.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(detail.Lines))
	}
}

func TestRegenerateReplacesLines(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	gradeFor(t, f, f.subject.ID, term.ID, "80")

	card, err := learning.GenerateReportCard(f.ctx, f.student.ID, term.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	second := subjectRow(t, f)
	gradeFor(t, f, second.ID, term.ID, "90")

	if _, err := learning.GenerateReportCard(f.ctx, f.student.ID, term.ID, nil); err != nil {
		t.Fatal(err)
	}

	detail, err := learning.ReportCard(f.ctx, f.student.ID, term.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.ID != card.ID {
		t.Fatalf("card = %d, want the same row %d", detail.ID, card.ID)
	}
	if len(detail.Lines) != 2 {
		t.Fatalf("lines = %d, want 2 after regeneration", len(detail.Lines))
	}
}

func TestRegeneratePublishedFails(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	gradeFor(t, f, f.subject.ID, term.ID, "80")

	card, err := learning.GenerateReportCard(f.ctx, f.student.ID, term.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.PublishReportCard(f.ctx, card.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := learning.GenerateReportCard(f.ctx, f.student.ID, term.ID, nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPublishReportCard(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	term := termInYear(t, f, 1)
	card, err := learning.GenerateReportCard(f.ctx, f.student.ID, term.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	published, err := learning.PublishReportCard(f.ctx, card.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.ReportCardStatusPublished || published.PublishedAt == nil {
		t.Fatalf("card = %+v, want published with a time", published)
	}

	if _, err := learning.PublishReportCard(f.ctx, card.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestReportCardIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	term := termInYear(t, other, 1)
	if _, err := learning.GenerateReportCard(other.ctx, other.student.ID, term.ID, nil); err != nil {
		t.Fatal(err)
	}

	if _, err := learning.ReportCard(f.ctx, other.student.ID, term.ID); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestReportCardsFilterClassAndTerm(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	first := termInYear(t, f, 1)
	second := termInYear(t, f, 2)

	for _, termID := range []int64{first.ID, second.ID} {
		if _, err := learning.GenerateReportCard(f.ctx, f.student.ID, termID, nil); err != nil {
			t.Fatal(err)
		}
	}

	byTerm, err := learning.ReportCards(f.ctx, 0, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(byTerm) != 1 {
		t.Fatalf("by term = %d, want 1", len(byTerm))
	}

	byClass, err := learning.ReportCards(f.ctx, f.class.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(byClass) != 2 {
		t.Fatalf("by class = %d, want 2", len(byClass))
	}
}

func TestManageReportCardsPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	other := setupFixtures(t, client)
	ctx := permissionContext(t, client, f.school, learning.PermissionReportCardsManage)

	if allowed, err := auth.Can(ctx, policies.ManageReportCards(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageReportCards(&other.school)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func gradeFor(t *testing.T, f fixtures, subjectID, termID int64, value string) {
	t.Helper()

	if _, err := learning.SaveGradeEntry(f.ctx, learning.GradeInput{
		StudentID: f.student.ID, SubjectID: subjectID, TermID: &termID, NumericScore: scorePtr(t, value),
	}); err != nil {
		t.Fatal(err)
	}
}

func subjectRow(t *testing.T, f fixtures) academicsmodels.Subject {
	t.Helper()

	subject, err := academics.CreateSubject(f.ctx, academics.SubjectInput{
		Code: "FIS-7", Name: "Fisika", WeeklyPeriods: 2,
		Grades: []academics.SubjectGradeInput{{GradeLevelID: f.grade.ID}},
	})
	if err != nil {
		t.Fatal(err)
	}

	return *subject
}
