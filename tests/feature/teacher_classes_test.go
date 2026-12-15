package feature_test

import (
	"testing"

	"app/modules/academics"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	"app/modules/scheduling"
	testkit "app/tests"
)

func TestTeacherClassesRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	ctx := platform.WithSchool(client.Context(), &tenant.school)

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: "T-001",
		Name:           "Budi Guru",
		Gender:         peoplemodels.GenderMale,
		UserID:         &tenant.user.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	year, grade := classFixtures(t, client, tenant)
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
	period, err := scheduling.CreatePeriod(ctx, scheduling.PeriodInput{Name: "Jam 1", Sequence: 1, StartsAtMinute: 420, EndsAtMinute: 465})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{
		ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1,
	}); err != nil {
		t.Fatal(err)
	}
	student, err := people.CreateStudent(ctx, people.StudentInput{
		NIS: "S-001", Name: "Siti Siswa", Gender: peoplemodels.GenderFemale, DateOfBirth: featureDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, student.ID, class.ID, people.EnrollmentInput{StartedOn: featureDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher/classes").
		AssertOK().
		AssertInertia("Teacher/Classes/Index").
		AssertProp("stats.classes", 1).
		AssertProp("selected.students.0.name", "Siti Siswa")
}

func TestTeacherClassesRequiresLinkedTeacher(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/teacher/classes").
		AssertForbidden()
}
