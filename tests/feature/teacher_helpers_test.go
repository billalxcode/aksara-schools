package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
)

type teacherPortalFixture struct {
	teacher peoplemodels.Teacher
	class   academicsmodels.Class
	subject academicsmodels.Subject
	period  schedmodels.TimetablePeriod
	student peoplemodels.Student
}

func newTeacherPortalFixture(t *testing.T, client *laraveltest.Client, tenantRow tenant) teacherPortalFixture {
	t.Helper()

	ctx := platform.WithSchool(client.Context(), &tenantRow.school)
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: "T-001",
		Name:           "Budi Guru",
		Gender:         peoplemodels.GenderMale,
		UserID:         &tenantRow.user.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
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

	return teacherPortalFixture{teacher: *teacher, class: *class, subject: *subject, period: *period, student: *student}
}
