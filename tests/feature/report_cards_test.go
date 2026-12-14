package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	testkit "app/tests"
)

func TestReportCardPagesRequireAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/report-cards").
		AssertRedirect("/login")
}

func TestReportCardIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/report-cards").
		AssertOK().
		AssertInertia("School/Admin/Academics/ReportCards/Index")
}

func TestReportCardCanBeGeneratedAndPublished(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	class, subject, _, _ := scheduleFixtures(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	term := reportCardTerm(t, ctx, class.AcademicYearID)
	student := reportCardStudent(t, ctx, class.ID)
	if _, err := learning.SaveGradeEntry(ctx, learning.GradeInput{
		StudentID: student.ID, SubjectID: subject.ID, TermID: &term.ID, NumericScore: reportCardDecimal(t, "88"),
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/report-cards/generate", url.Values{
			"student_id": {itoa(student.ID)},
			"term_id":    {itoa(term.ID)},
		}).
		AssertOK()

	card, err := model.Query[learningmodels.ReportCard]().WhereEq("student_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/report-cards/"+itoa(card.ID)+"/publish", nil).
		AssertOK()

	published, err := model.Query[learningmodels.ReportCard]().WhereEq("id", card.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.ReportCardStatusPublished || published.PublishedAt == nil {
		t.Fatalf("card = %+v, want published with a time", published)
	}
}

func TestReportCardsCanBeGeneratedInBulk(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	class, _, _, _ := scheduleFixtures(t, client, tenant)
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	term := reportCardTerm(t, ctx, class.AcademicYearID)
	for i := 0; i < 2; i++ {
		reportCardStudent(t, ctx, class.ID)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/report-cards/generate-all", url.Values{
			"class_id": {itoa(class.ID)},
			"term_id":  {itoa(term.ID)},
		}).
		AssertOK()

	count, err := model.Query[learningmodels.ReportCard]().WhereEq("term_id", term.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("cards = %d, want 2", count)
	}
}

func TestReportCardIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	class, _, _, _ := scheduleFixtures(t, client, first)
	ctx := platform.WithSchool(client.Context(), &first.school)

	term := reportCardTerm(t, ctx, class.AcademicYearID)
	student := reportCardStudent(t, ctx, class.ID)
	card, err := learning.GenerateReportCard(ctx, student.ID, term.ID, nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/report-cards/"+itoa(card.ID)+"/publish", nil).
		AssertForbidden()
}

func reportCardTerm(t *testing.T, ctx context.Context, yearID int64) academicsmodels.Term {
	t.Helper()

	term, err := academics.CreateTerm(ctx, yearID, academics.TermInput{
		Name: "Semester Ganjil", Sequence: 1, StartsOn: featureDate(t, "2026-07-15"), EndsOn: featureDate(t, "2026-12-20"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *term
}

var reportCardSeq int

func reportCardStudent(t *testing.T, ctx context.Context, classID int64) peoplemodels.Student {
	t.Helper()

	reportCardSeq++
	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS:         "R" + itoa(int64(reportCardSeq)),
		Name:        "Siswa " + itoa(int64(reportCardSeq)),
		Gender:      peoplemodels.GenderMale,
		DateOfBirth: featureDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, student.ID, classID, people.EnrollmentInput{StartedOn: featureDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	return *student
}

func reportCardDecimal(t *testing.T, value string) *numeric.Decimal {
	t.Helper()

	parsed, err := numeric.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return &parsed
}
