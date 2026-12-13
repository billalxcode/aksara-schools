package people_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/auth"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	"app/policies"
	testkit "app/tests"
)

func TestAssignTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	teacher := teacherAt(t, ctx, "198001")
	term := termIn(t, ctx, year.ID, 1)

	assignment, err := people.AssignTeacher(ctx, people.AssignmentInput{
		TeacherID: teacher.ID,
		SubjectID: subject.ID,
		ClassID:   class.ID,
		TermID:    &term.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if assignment.AcademicYearID != year.ID {
		t.Fatalf("academic year = %d, want %d from the class", assignment.AcademicYearID, year.ID)
	}
	if assignment.Role != peoplemodels.AssignmentSubjectTeacher {
		t.Fatalf("role = %q, want the subject teacher default", assignment.Role)
	}
	if assignment.EndedOn != nil {
		t.Fatal("a new assignment is already ended")
	}
}

func TestAssignRequiresActiveTeacher(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	teacher := teacherAt(t, ctx, "198001")

	if _, err := people.SetTeacherStatus(ctx, teacher.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	_, err := people.AssignTeacher(ctx, people.AssignmentInput{TeacherID: teacher.ID, SubjectID: subject.ID, ClassID: class.ID})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssignRejectsOtherSchoolRelations(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	yearA, gradeA := classSetup(t, ctxA)
	classA := createClass(t, ctxA, yearA.ID, gradeA.ID, "A", "7A", 32)
	subjectA := subjectIn(t, ctxA, gradeA.ID, "MTK-7")
	teacherA := teacherAt(t, ctxA, "A-001")
	termA := termIn(t, ctxA, yearA.ID, 1)

	yearB, gradeB := classSetup(t, ctxB)
	classB := createClass(t, ctxB, yearB.ID, gradeB.ID, "A", "7A", 32)
	subjectB := subjectIn(t, ctxB, gradeB.ID, "MTK-7")
	teacherB := teacherAt(t, ctxB, "B-001")

	base := people.AssignmentInput{TeacherID: teacherB.ID, SubjectID: subjectB.ID, ClassID: classB.ID}
	cases := map[string]func(*people.AssignmentInput){
		"teacher": func(in *people.AssignmentInput) { in.TeacherID = teacherA.ID },
		"subject": func(in *people.AssignmentInput) { in.SubjectID = subjectA.ID },
		"class":   func(in *people.AssignmentInput) { in.ClassID = classA.ID },
		"term":    func(in *people.AssignmentInput) { in.TermID = &termA.ID },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := base
			change(&in)

			if _, err := people.AssignTeacher(ctxB, in); !isStatus(err, 404) {
				t.Fatalf("error = %v, want 404", err)
			}
		})
	}
}

func TestAssignRejectsTermFromAnotherYear(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	teacher := teacherAt(t, ctx, "198001")
	term := termIn(t, ctx, year.ID, 1)

	next := nextYear(t, ctx)
	otherClass := createClass(t, ctx, next.ID, grade.ID, "B", "8B", 32)

	_, err := people.AssignTeacher(ctx, people.AssignmentInput{
		TeacherID: teacher.ID,
		SubjectID: subject.ID,
		ClassID:   otherClass.ID,
		TermID:    &term.ID,
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
	_ = class
}

func TestAssignRejectsDuplicate(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	teacher := teacherAt(t, ctx, "198001")

	in := people.AssignmentInput{TeacherID: teacher.ID, SubjectID: subject.ID, ClassID: class.ID}
	if _, err := people.AssignTeacher(ctx, in); err != nil {
		t.Fatal(err)
	}
	if _, err := people.AssignTeacher(ctx, in); !isStatus(err, 422) {
		t.Fatalf("duplicate error = %v, want 422", err)
	}
}

func TestAssignValidatesRole(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	teacher := teacherAt(t, ctx, "198001")

	_, err := people.AssignTeacher(ctx, people.AssignmentInput{
		TeacherID: teacher.ID, SubjectID: subject.ID, ClassID: class.ID, Role: "wizard",
	})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestEndAssignment(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	teacher := teacherAt(t, ctx, "198001")

	assignment, err := people.AssignTeacher(ctx, people.AssignmentInput{TeacherID: teacher.ID, SubjectID: subject.ID, ClassID: class.ID, StartedOn: parseDate(t, "2026-07-15")})
	if err != nil {
		t.Fatal(err)
	}

	ended, err := people.EndAssignment(ctx, assignment.ID, parseDate(t, "2026-12-20"))
	if err != nil {
		t.Fatal(err)
	}
	if ended.EndedOn == nil {
		t.Fatal("ended_on is empty")
	}

	if _, err := people.EndAssignment(ctx, assignment.ID, parseDate(t, "2026-12-21")); !isStatus(err, 422) {
		t.Fatalf("second end error = %v, want 422", err)
	}
}

func TestTeacherAssignmentsListsHistory(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	teacher := teacherAt(t, ctx, "198001")

	first, err := people.AssignTeacher(ctx, people.AssignmentInput{TeacherID: teacher.ID, SubjectID: subject.ID, ClassID: class.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EndAssignment(ctx, first.ID, parseDate(t, "2026-12-20")); err != nil {
		t.Fatal(err)
	}
	if _, err := people.AssignTeacher(ctx, people.AssignmentInput{TeacherID: teacher.ID, SubjectID: subject.ID, ClassID: class.ID, Role: peoplemodels.AssignmentCoTeacher}); err != nil {
		t.Fatal(err)
	}

	rows, err := people.TeacherAssignments(ctx, teacher.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want the ended and active assignment", len(rows))
	}
}

func TestClassAssignmentsListsActive(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	year, grade := classSetup(t, ctx)
	class := createClass(t, ctx, year.ID, grade.ID, "A", "7A", 32)
	subject := subjectIn(t, ctx, grade.ID, "MTK-7")
	first := teacherAt(t, ctx, "198001")
	second := teacherAt(t, ctx, "198002")

	ended, err := people.AssignTeacher(ctx, people.AssignmentInput{TeacherID: first.ID, SubjectID: subject.ID, ClassID: class.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.AssignTeacher(ctx, people.AssignmentInput{TeacherID: second.ID, SubjectID: subject.ID, ClassID: class.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := people.EndAssignment(ctx, ended.ID, parseDate(t, "2026-12-20")); err != nil {
		t.Fatal(err)
	}

	rows, err := people.ClassAssignments(ctx, class.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].TeacherID != second.ID {
		t.Fatalf("rows = %+v, want only the active one", rows)
	}
}

func TestManageTeacherAssignmentsPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)
	ctx := permissionContext(t, client, school, people.PermissionTeacherAssignmentsManage)

	if allowed, err := auth.Can(ctx, policies.ManageTeacherAssignments(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageTeacherAssignments(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func teacherAt(t *testing.T, ctx context.Context, nip string) peoplemodels.Teacher {
	t.Helper()

	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{
		EmployeeNumber: nip, Name: "Guru " + nip, Gender: peoplemodels.GenderMale,
	})
	if err != nil {
		t.Fatal(err)
	}

	return *teacher
}

func subjectIn(t *testing.T, ctx context.Context, gradeID int64, code string) academicsmodels.Subject {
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

func termIn(t *testing.T, ctx context.Context, yearID int64, sequence int) academicsmodels.Term {
	t.Helper()

	term, err := academics.CreateTerm(ctx, yearID, academics.TermInput{
		Name:     "Semester " + strconv.Itoa(sequence),
		Sequence: sequence,
		StartsOn: parseDate(t, "2026-07-15"),
		EndsOn:   parseDate(t, "2026-12-20"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return *term
}
