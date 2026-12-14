package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
	testkit "app/tests"
)

func TestSchedulePageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/schedule").
		AssertRedirect("/login")
}

func TestScheduleIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/schedule").
		AssertOK().
		AssertInertia("School/Admin/Scheduling/Schedule/Index").
		AssertProp("stats.slots", 0)
}

func TestScheduleSlotCanBeCreatedAndDeleted(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	class, subject, teacher, period := scheduleFixtures(t, client, tenant)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/schedule", url.Values{
			"class_id":    {itoa(class.ID)},
			"subject_id":  {itoa(subject.ID)},
			"teacher_id":  {itoa(teacher.ID)},
			"period_id":   {itoa(period.ID)},
			"day_of_week": {"1"},
		}).
		AssertOK()

	slot, err := model.Query[schedmodels.Schedule]().WhereEq("class_id", class.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/schedule/"+itoa(slot.ID)+"/destroy", nil).
		AssertOK()

	count, err := model.Query[schedmodels.Schedule]().WhereEq("class_id", class.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("slots = %d, want 0 after delete", count)
	}
}

func TestScheduleRejectsClassConflict(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	class, subject, teacher, period := scheduleFixtures(t, client, tenant)

	form := url.Values{
		"class_id":    {itoa(class.ID)},
		"subject_id":  {itoa(subject.ID)},
		"teacher_id":  {itoa(teacher.ID)},
		"period_id":   {itoa(period.ID)},
		"day_of_week": {"1"},
	}
	client.ActingAs(&tenant.user).Post("https://demo.example.com/school/schedule", form).AssertOK()
	client.ActingAs(&tenant.user).WithoutRedirects().Post("https://demo.example.com/school/schedule", form).AssertStatus(302)
}

func TestScheduleIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	class, subject, teacher, period := scheduleFixtures(t, client, first)

	client.ActingAs(&first.user).
		Post("https://satu.example.com/school/schedule", url.Values{
			"class_id":    {itoa(class.ID)},
			"subject_id":  {itoa(subject.ID)},
			"teacher_id":  {itoa(teacher.ID)},
			"period_id":   {itoa(period.ID)},
			"day_of_week": {"1"},
		}).AssertOK()

	slot, err := model.Query[schedmodels.Schedule]().WhereEq("class_id", class.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/schedule/"+itoa(slot.ID)+"/destroy", nil).
		AssertForbidden()
}

func scheduleFixtures(t *testing.T, client interface {
	Context() context.Context
}, tenantRow tenant) (academicsmodels.Class, academicsmodels.Subject, peoplemodels.Teacher, schedmodels.TimetablePeriod) {
	t.Helper()

	ctx := platform.WithSchool(client.Context(), &tenantRow.school)
	year, grade := classFixtures(t, client, tenantRow)

	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Code: "7A", Capacity: 32,
	})
	if err != nil {
		t.Fatal(err)
	}
	subject, err := academics.CreateSubject(ctx, academics.SubjectInput{
		Code: "MTK-7", Name: "Matematika", WeeklyPeriods: 4,
		Grades: []academics.SubjectGradeInput{{GradeLevelID: grade.ID}},
	})
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "198001", Name: "Budi Guru", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}
	period, err := scheduling.CreatePeriod(ctx, scheduling.PeriodInput{Name: "Jam 1", Sequence: 1, StartsAtMinute: 420, EndsAtMinute: 465})
	if err != nil {
		t.Fatal(err)
	}

	return *class, *subject, *teacher, *period
}
