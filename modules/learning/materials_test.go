package learning_test

import (
	"testing"

	"go.laravel.com/auth"

	"app/modules/academics"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateCourse(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	course, err := learning.CreateCourse(f.ctx, learning.CourseInput{
		ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "  Matematika Kelas 7  ",
	})
	if err != nil {
		t.Fatal(err)
	}

	if course.Status != learningmodels.CourseStatusDraft {
		t.Fatalf("status = %q, want draft", course.Status)
	}
	if course.AcademicYearID != f.year.ID || course.Title != "Matematika Kelas 7" {
		t.Fatalf("course = %+v, want the class's year and trimmed title", course)
	}
}

func TestCourseValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	long := make([]byte, 10001)
	for i := range long {
		long[i] = 'a'
	}

	valid := learning.CourseInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "Matematika"}
	cases := map[string]func(*learning.CourseInput){
		"empty title":      func(in *learning.CourseInput) { in.Title = " " },
		"long description": func(in *learning.CourseInput) { in.Description = string(long) },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := learning.CreateCourse(f.ctx, in); !isStatus(err, 422) {
				t.Fatalf("error = %v, want 422", err)
			}
		})
	}
}

func TestCourseRelationsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)

	base := learning.CourseInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "Matematika"}
	cases := map[string]func(*learning.CourseInput){
		"class":   func(in *learning.CourseInput) { in.ClassID = other.class.ID },
		"subject": func(in *learning.CourseInput) { in.SubjectID = other.subject.ID },
		"teacher": func(in *learning.CourseInput) { in.TeacherID = other.teacher.ID },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := base
			change(&in)

			if _, err := learning.CreateCourse(f.ctx, in); !isStatus(err, 404) {
				t.Fatalf("error = %v, want 404", err)
			}
		})
	}
}

func TestCourseRejectsInactiveTeacher(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)

	if _, err := people.SetTeacherStatus(f.ctx, f.teacher.ID, peoplemodels.EmploymentStatusOnLeave); err != nil {
		t.Fatal(err)
	}

	if _, err := learning.CreateCourse(f.ctx, learning.CourseInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "Matematika"}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCourseTermFromAnotherYear(t *testing.T) {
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

	_, err = learning.CreateCourse(f.ctx, learning.CourseInput{ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "Matematika", TermID: &term.ID})
	if !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestPublishCourse(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)

	published, err := learning.PublishCourse(f.ctx, course.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.CourseStatusPublished {
		t.Fatalf("status = %q, want published", published.Status)
	}

	if _, err := learning.PublishCourse(f.ctx, course.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestCreateLesson(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)

	lesson, err := learning.CreateLesson(f.ctx, course.ID, learning.LessonInput{Title: "  Pengantar  ", Content: "Isi materi", Position: 1})
	if err != nil {
		t.Fatal(err)
	}

	if lesson.Title != "Pengantar" || lesson.Status != learningmodels.LessonStatusDraft {
		t.Fatalf("lesson = %+v, want a trimmed draft", lesson)
	}
}

func TestLessonPositionUnique(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)

	if _, err := learning.CreateLesson(f.ctx, course.ID, learning.LessonInput{Title: "Satu", Position: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.CreateLesson(f.ctx, course.ID, learning.LessonInput{Title: "Dua", Position: 1}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestLessonsOrdered(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)

	for _, position := range []int{2, 1} {
		if _, err := learning.CreateLesson(f.ctx, course.ID, learning.LessonInput{Title: "Lesson", Position: position}); err != nil {
			t.Fatal(err)
		}
	}

	lessons, err := learning.Lessons(f.ctx, course.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(lessons) != 2 || lessons[0].Position != 1 || lessons[1].Position != 2 {
		t.Fatalf("lessons = %+v, want them ordered by position", lessons)
	}
}

func TestPublishLesson(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	lesson := lessonIn(t, f, course.ID, 1, false)

	published, err := learning.PublishLesson(f.ctx, lesson.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != learningmodels.LessonStatusPublished {
		t.Fatalf("status = %q, want published", published.Status)
	}

	if _, err := learning.PublishLesson(f.ctx, lesson.ID); !isStatus(err, 422) {
		t.Fatalf("second publish error = %v, want 422", err)
	}
}

func TestLessonValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)

	if _, err := learning.CreateLesson(f.ctx, course.ID, learning.LessonInput{Title: " ", Position: 1}); !isStatus(err, 422) {
		t.Fatalf("empty title error = %v, want 422", err)
	}
	if _, err := learning.CreateLesson(f.ctx, course.ID, learning.LessonInput{Title: "Lesson", Position: 0}); !isStatus(err, 422) {
		t.Fatalf("zero position error = %v, want 422", err)
	}
}

func TestRecordProgress(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	lesson := lessonIn(t, f, course.ID, 1, true)

	progress, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 100})
	if err != nil {
		t.Fatal(err)
	}

	if progress.SecondsSpent != 100 || progress.CompletedAt != nil {
		t.Fatalf("progress = %+v, want 100 seconds and no completion", progress)
	}
}

func TestProgressAccumulates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	lesson := lessonIn(t, f, course.ID, 1, true)

	if _, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 100}); err != nil {
		t.Fatal(err)
	}
	progress, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 200})
	if err != nil {
		t.Fatal(err)
	}

	if progress.SecondsSpent != 300 {
		t.Fatalf("seconds = %d, want 300", progress.SecondsSpent)
	}
}

func TestProgressCompletes(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	lesson := lessonIn(t, f, course.ID, 1, true)

	first, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 50, Completed: true})
	if err != nil {
		t.Fatal(err)
	}
	if first.CompletedAt == nil {
		t.Fatal("completed_at is empty")
	}

	second, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 10, Completed: true})
	if err != nil {
		t.Fatal(err)
	}
	if !second.CompletedAt.Equal(*first.CompletedAt) {
		t.Fatal("completed_at changed on a second completion")
	}
}

func TestProgressRequiresEnrollment(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	lesson := lessonIn(t, f, course.ID, 1, true)

	outsider, err := people.CreateStudent(f.ctx, people.StudentInput{
		NIS: "2026999", Name: "Siswa Lain", Gender: peoplemodels.GenderMale, DateOfBirth: parseDate(t, "2012-05-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: outsider.ID, SecondsSpent: 10}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestProgressRequiresPublishedLesson(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	lesson := lessonIn(t, f, course.ID, 1, false)

	if _, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 10}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestProgressIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	other := setupFixtures(t, client)
	f := setupFixtures(t, client)
	course := courseIn(t, other)
	lesson := lessonIn(t, other, course.ID, 1, true)

	if _, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 10}); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestProgressValidates(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	lesson := lessonIn(t, f, course.ID, 1, true)

	cases := []learning.ProgressInput{
		{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: -1},
		{LessonID: lesson.ID, StudentID: f.student.ID, SecondsSpent: 86401},
		{LessonID: lesson.ID, StudentID: f.student.ID},
	}
	for _, in := range cases {
		if _, err := learning.RecordLessonProgress(f.ctx, in); !isStatus(err, 422) {
			t.Errorf("RecordLessonProgress(%+v) error = %v, want 422", in, err)
		}
	}
}

func TestCourseProgressSummary(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	course := courseIn(t, f)
	first := lessonIn(t, f, course.ID, 1, true)
	second := lessonIn(t, f, course.ID, 2, true)

	if _, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: first.ID, StudentID: f.student.ID, SecondsSpent: 100, Completed: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := learning.RecordLessonProgress(f.ctx, learning.ProgressInput{LessonID: second.ID, StudentID: f.student.ID, SecondsSpent: 50}); err != nil {
		t.Fatal(err)
	}

	summary, err := learning.CourseProgress(f.ctx, course.ID, f.student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalLessons != 2 || summary.CompletedLessons != 1 || summary.SecondsSpent != 150 {
		t.Fatalf("summary = %+v, want 2 lessons, 1 completed, 150 seconds", summary)
	}
}

func TestManageLearningPolicy(t *testing.T) {
	client := testkit.New(t)
	f := setupFixtures(t, client)
	other := setupFixtures(t, client)
	ctx := permissionContext(t, client, f.school, learning.PermissionLearningManage)

	if allowed, err := auth.Can(ctx, policies.ManageLearning(&f.school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageLearning(&other.school)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}
}

func courseIn(t *testing.T, f fixtures) learningmodels.LearningCourse {
	t.Helper()

	course, err := learning.CreateCourse(f.ctx, learning.CourseInput{
		ClassID: f.class.ID, SubjectID: f.subject.ID, TeacherID: f.teacher.ID, Title: "Matematika",
	})
	if err != nil {
		t.Fatal(err)
	}

	return *course
}

func lessonIn(t *testing.T, f fixtures, courseID int64, position int, publish bool) learningmodels.LearningLesson {
	t.Helper()

	lesson, err := learning.CreateLesson(f.ctx, courseID, learning.LessonInput{Title: "Lesson", Content: "Isi", Position: position})
	if err != nil {
		t.Fatal(err)
	}
	if publish {
		if _, err := learning.PublishLesson(f.ctx, lesson.ID); err != nil {
			t.Fatal(err)
		}
	}

	return *lesson
}
