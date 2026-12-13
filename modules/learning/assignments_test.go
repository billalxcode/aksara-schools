package learning_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/documents"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

type fixtures struct {
	school  platformmodels.School
	ctx     context.Context
	year    academicsmodels.AcademicYear
	grade   academicsmodels.GradeLevel
	class   academicsmodels.Class
	subject academicsmodels.Subject
	teacher peoplemodels.Teacher
	student peoplemodels.Student
}

func setupFixtures(t *testing.T, client *laraveltest.Client) fixtures {
	t.Helper()

	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	year, err := academics.CreateAcademicYear(ctx, academics.AcademicYearInput{
		Label: "2026/2027", StartsOn: parseDate(t, "2026-07-01"), EndsOn: parseDate(t, "2027-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}
	grade, err := academics.CreateGradeLevel(ctx, academics.GradeLevelInput{Code: "7", Name: "Kelas 7"})
	if err != nil {
		t.Fatal(err)
	}
	class, err := academics.CreateClass(ctx, academics.ClassInput{
		AcademicYearID: year.ID, GradeLevelID: grade.ID, Section: "A", Code: "7A", Capacity: 32,
	})
	if err != nil {
		t.Fatal(err)
	}
	subject, err := academics.CreateSubject(ctx, academics.SubjectInput{
		Code: "MTK-7", Name: "Matematika", WeeklyPeriods: 2,
		Grades: []academics.SubjectGradeInput{{GradeLevelID: grade.ID}},
	})
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := people.CreateTeacher(ctx, people.TeacherInput{EmployeeNumber: "198001", Name: "Budi Guru", Gender: peoplemodels.GenderMale})
	if err != nil {
		t.Fatal(err)
	}
	student, err := people.CreateStudent(ctx, people.StudentInput{NIS: "2026001", Name: "Siti Siswa", Gender: peoplemodels.GenderFemale, DateOfBirth: parseDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := people.EnrollStudent(ctx, student.ID, class.ID, people.EnrollmentInput{StartedOn: parseDate(t, "2026-07-01")}); err != nil {
		t.Fatal(err)
	}

	return fixtures{school: school, ctx: ctx, year: *year, grade: *grade, class: *class, subject: *subject, teacher: *teacher, student: *student}
}

func TestCreateAssignment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	assignment, err := learning.CreateAssignment(f.ctx, assignmentInput(t, f))
	if err != nil {
		t.Fatal(err)
	}

	if assignment.Status != learningmodels.AssignmentStatusDraft {
		t.Fatalf("status = %q, want draft", assignment.Status)
	}
	if assignment.Title != "Tugas 1" || assignment.ClassID != f.class.ID {
		t.Fatalf("assignment = %+v, want the stored fields", assignment)
	}
}

func TestCreateAssignmentValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	long := make([]byte, 10001)
	for i := range long {
		long[i] = 'a'
	}

	valid := assignmentInput(t, f)
	cases := map[string]func(*learning.AssignmentInput){
		"empty title":       func(in *learning.AssignmentInput) { in.Title = " " },
		"long instructions": func(in *learning.AssignmentInput) { in.Instructions = string(long) },
		"zero assigned on":  func(in *learning.AssignmentInput) { in.AssignedOn = date.Date{} },
		"due before start":  func(in *learning.AssignmentInput) { in.DueAt = in.AssignedOn.In(time.UTC).Add(-time.Hour) },
		"zero max score":    func(in *learning.AssignmentInput) { in.MaxScore = ptr(numeric.MustParse("0")) },
		"huge max score":    func(in *learning.AssignmentInput) { in.MaxScore = ptr(numeric.MustParse("10000")) },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := learning.CreateAssignment(f.ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestAssignmentRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)

	base := assignmentInput(t, f)
	cases := map[string]func(*learning.AssignmentInput){
		"class":   func(in *learning.AssignmentInput) { in.ClassID = other.class.ID },
		"subject": func(in *learning.AssignmentInput) { in.SubjectID = other.subject.ID },
		"teacher": func(in *learning.AssignmentInput) { in.TeacherID = other.teacher.ID },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := base
			change(&in)

			if _, err := learning.CreateAssignment(f.ctx, in); !isStatus(err, 404) {
				t.Fatalf("error = %v, want 404", err)
			}
		})
	}
}

func TestAssignmentRejectsInactiveTeacher(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	if _, err := people.SetTeacherStatus(f.ctx, f.teacher.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	if _, err := learning.CreateAssignment(f.ctx, assignmentInput(t, f)); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestTermFromAnotherYear(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	next, err := academics.CreateAcademicYear(f.ctx, academics.AcademicYearInput{
		Label: "2027/2028", StartsOn: parseDate(t, "2027-07-01"), EndsOn: parseDate(t, "2028-06-30"),
	})
	if err != nil {
		t.Fatal(err)
	}
	term, err := academics.CreateTerm(f.ctx, next.ID, academics.TermInput{
		Name: "Semester Ganjil", Sequence: 1, StartsOn: parseDate(t, "2027-07-15"), EndsOn: parseDate(t, "2027-12-20"),
	})
	if err != nil {
		t.Fatal(err)
	}

	in := assignmentInput(t, f)
	in.TermID = &term.ID
	if _, err := learning.CreateAssignment(f.ctx, in); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPublishAssignment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	assignment, err := learning.CreateAssignment(f.ctx, assignmentInput(t, f))
	if err != nil {
		t.Fatal(err)
	}

	published, err := learning.PublishAssignment(f.ctx, assignment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.AssignmentStatusPublished {
		t.Fatalf("status = %q, want published", published.Status)
	}

	if _, err := learning.PublishAssignment(f.ctx, assignment.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestSubmitAssignment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assignment := published(t, f)

	submission, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "  Jawaban  "})
	if err != nil {
		t.Fatal(err)
	}

	if submission.Content == nil || *submission.Content != "Jawaban" {
		t.Fatalf("content = %v, want it trimmed", submission.Content)
	}
	if submission.Status != learningmodels.SubmissionStatusSubmitted {
		t.Fatalf("status = %q, want submitted", submission.Status)
	}
}

func TestSubmitLate(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	in := assignmentInput(t, f)
	in.DueAt = time.Now().UTC().Add(-24 * time.Hour)
	assignment, err := learning.CreateAssignment(f.ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.PublishAssignment(f.ctx, assignment.ID); err != nil {
		t.Fatal(err)
	}

	submission, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "Terlambat"})
	if err != nil {
		t.Fatal(err)
	}
	if submission.Status != learningmodels.SubmissionStatusLate {
		t.Fatalf("status = %q, want late", submission.Status)
	}
}

func TestSubmitRequiresEnrollment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assignment := published(t, f)
	outsider, err := people.CreateStudent(f.ctx, people.StudentInput{NIS: "2026999", Name: "Lain", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: outsider.ID, Content: "x"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSubmitRequiresPublished(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	assignment, err := learning.CreateAssignment(f.ctx, assignmentInput(t, f))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "x"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSubmitValidatesContent(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assignment := published(t, f)

	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID}); !isStatus(err, 422) {
		t.Fatalf("empty error = %v, want 422", err)
	}

	long := make([]byte, 20001)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: string(long)}); !isStatus(err, 422) {
		t.Fatalf("long error = %v, want 422", err)
	}
}

func TestSubmitFileIsSchoolScoped(t *testing.T) {
	client := testkit.New(t, laraveltest.FakeDisk())
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	assignment := published(t, f)

	file, err := documents.StoreFile(other.ctx, documents.FileInput{OriginalName: "jawaban.txt", MimeType: "text/plain", Content: []byte("x")})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, FileID: &file.ID}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestResubmitBeforeGraded(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assignment := published(t, f)

	first, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "Pertama"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "Kedua"})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || *second.Content != "Kedua" {
		t.Fatalf("second = %+v, want the same row updated", second)
	}

	count, err := model.Query[learningmodels.AssignmentSubmission]().WhereEq("assignment_id", assignment.ID).Count(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}
}

func TestResubmitAfterGraded(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assignment := published(t, f)

	submission, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "Jawaban"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.GradeSubmission(f.ctx, submission.ID, numeric.MustParse("90"), "Bagus", nil); err != nil {
		t.Fatal(err)
	}

	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "Revisi"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestGradeSubmission(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assignment := published(t, f)
	grader := client.Create(corefactories.User)

	submission, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "Jawaban"})
	if err != nil {
		t.Fatal(err)
	}

	graded, err := learning.GradeSubmission(f.ctx, submission.ID, numeric.MustParse("90.5"), "Bagus", &grader.ID)
	if err != nil {
		t.Fatal(err)
	}
	if graded.Status != learningmodels.SubmissionStatusGraded || graded.Score == nil || graded.GradedAt == nil {
		t.Fatalf("graded = %+v, want a graded row with metadata", graded)
	}
	if graded.Feedback == nil || *graded.Feedback != "Bagus" {
		t.Fatalf("feedback = %v, want Bagus", graded.Feedback)
	}
}

func TestGradeRejectsScoreAboveMax(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	assignment := published(t, f)

	submission, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: assignment.ID, StudentID: f.student.ID, Content: "Jawaban"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.GradeSubmission(f.ctx, submission.ID, numeric.MustParse("101"), "", nil); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestAssignmentsFilterClass(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	first := published(t, f)

	otherClass, err := academics.CreateClass(f.ctx, academics.ClassInput{AcademicYearID: f.year.ID, GradeLevelID: f.grade.ID, Section: "B", Code: "7B", Capacity: 32})
	if err != nil {
		t.Fatal(err)
	}
	in := assignmentInput(t, f)
	in.ClassID = otherClass.ID
	second, err := learning.CreateAssignment(f.ctx, in)
	if err != nil {
		t.Fatal(err)
	}

	rows, err := learning.Assignments(f.ctx, f.class.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ID != first.ID {
		t.Fatalf("rows = %+v, want only the first class", rows)
	}
	if second.ClassID != otherClass.ID {
		t.Fatalf("second = %+v, want the other class", second)
	}
}

func TestSubmissionsFilterAssignment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	first := published(t, f)
	second := published(t, f)

	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: first.ID, StudentID: f.student.ID, Content: "A"}); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.SubmitAssignment(f.ctx, learning.SubmissionInput{AssignmentID: second.ID, StudentID: f.student.ID, Content: "B"}); err != nil {
		t.Fatal(err)
	}

	rows, err := learning.Submissions(f.ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].AssignmentID != first.ID {
		t.Fatalf("rows = %+v, want only the first assignment", rows)
	}
}

func TestManageAssignmentsPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	other := setupFixtures(t, client)

	ctx := permissionContext(t, client, f.school, learning.PermissionAssignmentsManage)

	if allowed, err := auth.Can(ctx, policies.ManageAssignments(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageAssignments(&other.school)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func assignmentInput(t *testing.T, f fixtures) learning.AssignmentInput {
	t.Helper()

	return learning.AssignmentInput{
		ClassID:      f.class.ID,
		SubjectID:    f.subject.ID,
		TeacherID:    f.teacher.ID,
		Title:        "Tugas 1",
		Instructions: "Kerjakan soal.",
		AssignedOn:   date.Of(time.Now().UTC().Add(-24 * time.Hour)),
		DueAt:        time.Now().UTC().Add(24 * time.Hour),
		MaxScore:     ptr(numeric.MustParse("100")),
	}
}

func published(t *testing.T, f fixtures) learningmodels.Assignment {
	t.Helper()

	assignment, err := learning.CreateAssignment(f.ctx, assignmentInput(t, f))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := learning.PublishAssignment(f.ctx, assignment.ID); err != nil {
		t.Fatal(err)
	}

	return *assignment
}

func parseDate(t *testing.T, value string) date.Date {
	t.Helper()

	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

func ptr[T any](value T) *T {
	return &value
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

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
