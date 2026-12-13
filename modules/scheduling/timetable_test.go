package scheduling_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/modules/scheduling"
	schedmodels "app/modules/scheduling/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreatePeriod(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	for _, in := range []scheduling.PeriodInput{
		{Name: "Jam 2", Sequence: 2, StartsAtMinute: 8 * 60, EndsAtMinute: 8*60 + 45},
		{Name: "Jam 1", Sequence: 1, StartsAtMinute: 7 * 60, EndsAtMinute: 7*60 + 45},
	} {
		if _, err := scheduling.CreatePeriod(ctx, in); err != nil {
			t.Fatal(err)
		}
	}

	periods, err := scheduling.Periods(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(periods) != 2 || periods[0].Sequence != 1 || periods[1].Sequence != 2 {
		t.Fatalf("periods = %+v, want them ordered by sequence", periods)
	}
}

func TestPeriodValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := scheduling.PeriodInput{Name: "Jam 1", Sequence: 1, StartsAtMinute: 420, EndsAtMinute: 465}
	cases := map[string]func(*scheduling.PeriodInput){
		"empty name":   func(in *scheduling.PeriodInput) { in.Name = "" },
		"zero seq":     func(in *scheduling.PeriodInput) { in.Sequence = 0 },
		"negative":     func(in *scheduling.PeriodInput) { in.StartsAtMinute = -1 },
		"too late":     func(in *scheduling.PeriodInput) { in.EndsAtMinute = 1440 },
		"end too soon": func(in *scheduling.PeriodInput) { in.EndsAtMinute = in.StartsAtMinute },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := scheduling.CreatePeriod(ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestPeriodSequenceUnique(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	in := scheduling.PeriodInput{Name: "Jam 1", Sequence: 1, StartsAtMinute: 420, EndsAtMinute: 465}
	if _, err := scheduling.CreatePeriod(ctx, in); err != nil {
		t.Fatal(err)
	}

	in.Name = "Jam lain"
	if _, err := scheduling.CreatePeriod(ctx, in); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCreateSchedule(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, class, subject, teacher, period := scheduleFixtures(t, ctx)

	entry, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{
		ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	if entry.AcademicYearID != year.ID {
		t.Fatalf("academic year = %d, want %d from the class", entry.AcademicYearID, year.ID)
	}
	if entry.DayOfWeek != 1 {
		t.Fatalf("day = %d, want 1", entry.DayOfWeek)
	}
}

func TestScheduleRejectsInactiveTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	_, class, subject, teacher, period := scheduleFixtures(t, ctx)

	if _, err := people.SetTeacherStatus(ctx, teacher.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	_, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestScheduleRejectsOtherSchoolRelations(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	_, classA, subjectA, teacherA, periodA := scheduleFixtures(t, ctxA)
	_, classB, subjectB, teacherB, periodB := scheduleFixtures(t, ctxB)

	base := scheduling.ScheduleInput{ClassID: classB.ID, SubjectID: subjectB.ID, TeacherID: teacherB.ID, PeriodID: periodB.ID, DayOfWeek: 1}
	cases := map[string]func(*scheduling.ScheduleInput){
		"class":   func(in *scheduling.ScheduleInput) { in.ClassID = classA.ID },
		"subject": func(in *scheduling.ScheduleInput) { in.SubjectID = subjectA.ID },
		"teacher": func(in *scheduling.ScheduleInput) { in.TeacherID = teacherA.ID },
		"period":  func(in *scheduling.ScheduleInput) { in.PeriodID = periodA.ID },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := base
			change(&in)

			if _, err := scheduling.CreateSchedule(ctxB, in); !isStatus(err, 404) {
				t.Fatalf("error = %v, want 404", err)
			}
		})
	}
}

func TestScheduleRejectsTermFromAnotherYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, class, subject, teacher, period := scheduleFixtures(t, ctx)
	term := termRow(t, ctx, year.ID)

	next := nextYear(t, ctx)
	otherClass := classIn(t, ctx, next.ID, class.GradeLevelID, "B", "8B")

	_, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{
		ClassID: otherClass.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1, TermID: &term.ID,
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestScheduleRejectsClassConflict(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	_, class, subject, teacher, period := scheduleFixtures(t, ctx)
	other := teacherIn(t, ctx, "198002")

	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1}); err != nil {
		t.Fatal(err)
	}

	_, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: other.ID, PeriodID: period.ID, DayOfWeek: 1})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestScheduleRejectsTeacherConflict(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	_, class, subject, teacher, period := scheduleFixtures(t, ctx)
	otherClass := classIn(t, ctx, class.AcademicYearID, class.GradeLevelID, "B", "7B")

	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1}); err != nil {
		t.Fatal(err)
	}

	_, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: otherClass.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestScheduleAllowsSameTeacherOtherDay(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	_, class, subject, teacher, period := scheduleFixtures(t, ctx)
	otherClass := classIn(t, ctx, class.AcademicYearID, class.GradeLevelID, "B", "7B")

	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1}); err != nil {
		t.Fatal(err)
	}

	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: otherClass.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 2}); err != nil {
		t.Fatalf("same teacher on another day = %v, want it allowed", err)
	}
}

func TestScheduleValidatesDay(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	_, class, subject, teacher, period := scheduleFixtures(t, ctx)

	for _, day := range []int{0, 8} {
		_, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: day})
		if !isStatus(err, 422) {
			t.Errorf("day %d error = %v, want 422", day, err)
		}
	}
}

func TestSchedulesFiltersClass(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	_, class, subject, teacher, period := scheduleFixtures(t, ctx)
	otherClass := classIn(t, ctx, class.AcademicYearID, class.GradeLevelID, "B", "7B")

	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 3}); err != nil {
		t.Fatal(err)
	}
	otherTeacher := teacherIn(t, ctx, "198002")
	if _, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: otherClass.ID, SubjectID: subject.ID, TeacherID: otherTeacher.ID, PeriodID: period.ID, DayOfWeek: 1}); err != nil {
		t.Fatal(err)
	}

	rows, err := scheduling.Schedules(ctx, class.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ClassID != class.ID {
		t.Fatalf("rows = %+v, want only the requested class", rows)
	}
}

func TestDeleteSchedule(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	_, class, subject, teacher, period := scheduleFixtures(t, ctx)

	entry, err := scheduling.CreateSchedule(ctx, scheduling.ScheduleInput{ClassID: class.ID, SubjectID: subject.ID, TeacherID: teacher.ID, PeriodID: period.ID, DayOfWeek: 1})
	if err != nil {
		t.Fatal(err)
	}

	if err := scheduling.DeleteSchedule(ctx, entry.ID); err != nil {
		t.Fatal(err)
	}
	if err := scheduling.DeleteSchedule(ctx, entry.ID); !isStatus(err, 404) {
		t.Fatalf("second delete error = %v, want 404", err)
	}
}

func TestManageTimetablePolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, scheduling.PermissionTimetableManage)

	if allowed, err := auth.Can(ctx, policies.ManageTimetable(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageTimetable(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func scheduleFixtures(t *testing.T, ctx context.Context) (academicsmodels.AcademicYear, academicsmodels.Class, academicsmodels.Subject, peoplemodels.Teacher, schedmodels.TimetablePeriod) {
	t.Helper()

	year := yearRow(t, ctx)
	grade := gradeRow(t, ctx)
	class := classIn(t, ctx, year.ID, grade.ID, "A", "7A")
	subject := subjectRow(t, ctx, grade.ID, "MTK-7")
	teacher := teacherIn(t, ctx, "198001")
	period := periodRow(t, ctx, 1)

	return year, class, subject, teacher, period
}

func yearRow(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2026/2027", StartsOn: parseDate(t, "2026-07-01"), EndsOn: parseDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}

func nextYear(t *testing.T, ctx context.Context) academicsmodels.AcademicYear {
	t.Helper()

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2027/2028", StartsOn: parseDate(t, "2027-07-01"), EndsOn: parseDate(t, "2028-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *year
}

func gradeRow(t *testing.T, ctx context.Context) academicsmodels.GradeLevel {
	t.Helper()

	grade, err := academics.CreateGradeLevel(ctx, academics.GradeLevelInput{Code: "7", Name: "Kelas 7"})
	if err != nil {
		t.Fatal(err)
	}

	return *grade
}

func classIn(t *testing.T, ctx context.Context, yearID, gradeID int64, section, code string) academicsmodels.Class {
	t.Helper()

	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: yearID, GradeLevelID: gradeID, Section: section, Code: code, Capacity: 32,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *class
}

func subjectRow(t *testing.T, ctx context.Context, gradeID int64, code string) academicsmodels.Subject {
	t.Helper()

	subject, err := academics.CreateSubject(ctx, academics.SubjectInput{
		Code: code, Name: "Matematika", WeeklyPeriods: 2,
		Grades: []academics.SubjectGradeInput{{GradeLevelID: gradeID}},
	})
	if err != nil {
		t.Fatal(err)
	}

	return *subject
}

func teacherIn(t *testing.T, ctx context.Context, nip string) peoplemodels.Teacher {
	t.Helper()

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: nip, Name: "Guru " + nip, Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}

	return *teacher
}

func periodRow(t *testing.T, ctx context.Context, sequence int) schedmodels.TimetablePeriod {
	t.Helper()

	period, err := scheduling.CreatePeriod(ctx, scheduling.PeriodInput{
		Name: "Jam 1", Sequence: sequence, StartsAtMinute: 420, EndsAtMinute: 465,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *period
}

func termRow(t *testing.T, ctx context.Context, yearID int64) academicsmodels.Term {
	t.Helper()

	term, err := academics.CreateTerm(ctx, yearID, academics.TermInput{
		Name: "Semester Ganjil", Sequence: 1, StartsOn: parseDate(t, "2026-07-15"), EndsOn: parseDate(t, "2026-12-20"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *term
}

func permissionContext(t *testing.T, client *laraveltest.Client, school platformmodels.School, key string) context.Context {
	t.Helper()

	user := client.Create(corefactories.User)
	permission := client.Create(identityfactories.Permission, func(permission *identitymodels.Permission) {
		permission.Key = key
	})
	role := client.Create(identityfactories.Role.For("school", school))
	client.Create(identityfactories.RolePermission.For("role", role).For("permission", permission))
	membership := client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))
	membership.RoleID = &role.ID

	return auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)
}

func parseDate(t *testing.T, value string) date.Date {
	t.Helper()

	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
