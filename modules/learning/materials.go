package learning

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

// PermissionLearningManage guards courses and lessons.
const PermissionLearningManage = "learning.materials.manage"

// CourseInput describes a learning course.
type CourseInput struct {
	ClassID     int64
	SubjectID   int64
	TeacherID   int64
	TermID      *int64
	Title       string
	Description string
}

// LessonInput describes one lesson.
type LessonInput struct {
	Title     string
	Content   string
	Position  int
	ReleaseAt *time.Time
}

// ProgressInput describes a student's work on a lesson.
type ProgressInput struct {
	LessonID     int64
	StudentID    int64
	SecondsSpent int
	Completed    bool
}

// CourseProgressSummary is one student's progress through a course.
type CourseProgressSummary struct {
	TotalLessons     int `json:"total_lessons"`
	CompletedLessons int `json:"completed_lessons"`
	SecondsSpent     int `json:"seconds_spent"`
}

// CreateCourse stores a draft course for the school in ctx.
func CreateCourse(ctx context.Context, in CourseInput) (*models.LearningCourse, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	class, err := model.Query[academicsmodels.Class]().WhereEq("id", in.ClassID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
		}

		return nil, err
	}

	if _, err := model.Query[academicsmodels.Subject]().WhereEq("id", in.SubjectID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Mapel tidak ditemukan.")
		}

		return nil, err
	}

	teacher, err := model.Query[peoplemodels.Teacher]().WhereEq("id", in.TeacherID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Guru tidak ditemukan.")
		}

		return nil, err
	}
	if teacher.EmploymentStatus != peoplemodels.EmploymentStatusActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru tidak aktif.")
	}

	if in.TermID != nil {
		term, err := model.Query[academicsmodels.Term]().WhereEq("id", *in.TermID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
			}

			return nil, err
		}
		if term.AcademicYearID != class.AcademicYearID {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Semester bukan milik tahun ajaran kelas.")
		}
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}

	description := strings.TrimSpace(in.Description)
	if len(description) > 10000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Deskripsi maksimal 10000 karakter.")
	}
	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}

	row := &models.LearningCourse{
		SchoolID:       schoolID,
		ClassID:        class.ID,
		SubjectID:      in.SubjectID,
		TeacherID:      teacher.ID,
		AcademicYearID: class.AcademicYearID,
		TermID:         in.TermID,
		Title:          title,
		Description:    descriptionPtr,
		Status:         models.CourseStatusDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// PublishCourse opens a draft course.
func PublishCourse(ctx context.Context, id int64) (*models.LearningCourse, error) {
	row, err := courseRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.CourseStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Course tidak dapat diterbitkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.CourseStatusPublished}); err != nil {
		return nil, err
	}

	return row, nil
}

// Courses lists the school's courses, optionally for one class.
func Courses(ctx context.Context, classID int64) ([]models.LearningCourse, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.LearningCourse]().WhereEq("school_id", schoolID)
	if classID != 0 {
		class, err := model.Query[academicsmodels.Class]().WhereEq("id", classID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
			}

			return nil, err
		}
		query = query.WhereEq("class_id", class.ID)
	}

	return query.OrderByDesc("id").Get(ctx)
}

// CreateLesson adds an ordered lesson to a course of the school in ctx.
func CreateLesson(ctx context.Context, courseID int64, in LessonInput) (*models.LearningLesson, error) {
	course, err := courseRow(ctx, courseID)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul lesson wajib diisi maksimal 150 karakter.")
	}

	content := strings.TrimSpace(in.Content)
	if len(content) > 50000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Konten maksimal 50000 karakter.")
	}
	var contentPtr *string
	if content != "" {
		contentPtr = &content
	}

	if in.Position < 1 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Posisi minimal 1.")
	}

	var releaseAt *time.Time
	if in.ReleaseAt != nil {
		value := in.ReleaseAt.UTC()
		releaseAt = &value
	}

	row := &models.LearningLesson{
		SchoolID:  course.SchoolID,
		CourseID:  course.ID,
		Title:     title,
		Content:   contentPtr,
		Position:  in.Position,
		Status:    models.LessonStatusDraft,
		ReleaseAt: releaseAt,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Posisi lesson sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// PublishLesson opens a draft lesson.
func PublishLesson(ctx context.Context, id int64) (*models.LearningLesson, error) {
	row, err := lessonRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.LessonStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Lesson tidak dapat diterbitkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.LessonStatusPublished}); err != nil {
		return nil, err
	}

	return row, nil
}

// Lessons lists a course's lessons in order.
func Lessons(ctx context.Context, courseID int64) ([]models.LearningLesson, error) {
	course, err := courseRow(ctx, courseID)
	if err != nil {
		return nil, err
	}

	return model.Query[models.LearningLesson]().WhereEq("course_id", course.ID).OrderBy("position").Get(ctx)
}

// RecordLessonProgress accumulates a student's time on a lesson and records
// completion.
func RecordLessonProgress(ctx context.Context, in ProgressInput) (*models.LearningProgress, error) {
	lesson, err := lessonRow(ctx, in.LessonID)
	if err != nil {
		return nil, err
	}
	if lesson.Status != models.LessonStatusPublished {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Lesson belum diterbitkan.")
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", in.StudentID).WhereEq("school_id", lesson.SchoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	course, err := model.Query[models.LearningCourse]().WhereEq("id", lesson.CourseID).WhereEq("school_id", lesson.SchoolID).First(ctx)
	if err != nil {
		return nil, err
	}

	enrolled, err := model.Query[peoplemodels.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("class_id", course.ClassID).
		WhereNull("ended_on").
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa tidak terdaftar aktif di kelas ini.")
	}

	if in.SecondsSpent < 0 || in.SecondsSpent > 86400 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Detik belajar harus 0 sampai 86400.")
	}
	if in.SecondsSpent == 0 && !in.Completed {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi waktu belajar atau tandai selesai.")
	}

	now := date.Now(ctx).UTC()
	existing, err := model.Query[models.LearningProgress]().
		WhereEq("lesson_id", lesson.ID).
		WhereEq("student_id", student.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		values := db.Values{"seconds_spent": existing.SecondsSpent + in.SecondsSpent}
		if in.Completed && existing.CompletedAt == nil {
			values["completed_at"] = now
		}
		if err := model.Update(ctx, &existing, values); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.LearningProgress{
		SchoolID:     lesson.SchoolID,
		LessonID:     lesson.ID,
		StudentID:    student.ID,
		SecondsSpent: in.SecondsSpent,
	}
	if in.Completed {
		row.CompletedAt = &now
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// CourseProgress summarizes one student's completed lessons and time.
func CourseProgress(ctx context.Context, courseID, studentID int64) (CourseProgressSummary, error) {
	var summary CourseProgressSummary

	course, err := courseRow(ctx, courseID)
	if err != nil {
		return summary, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", course.SchoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return summary, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return summary, err
	}

	lessons, err := model.Query[models.LearningLesson]().
		WhereEq("course_id", course.ID).
		WhereEq("status", models.LessonStatusPublished).
		Get(ctx)
	if err != nil {
		return summary, err
	}
	summary.TotalLessons = len(lessons)
	if len(lessons) == 0 {
		return summary, nil
	}

	ids := make([]int64, len(lessons))
	for i, lesson := range lessons {
		ids[i] = lesson.ID
	}

	rows, err := model.Query[models.LearningProgress]().
		WhereEq("student_id", student.ID).
		WhereIn("lesson_id", ids).
		Get(ctx)
	if err != nil {
		return summary, err
	}

	for _, row := range rows {
		summary.SecondsSpent += row.SecondsSpent
		if row.CompletedAt != nil {
			summary.CompletedLessons++
		}
	}

	return summary, nil
}

func courseRow(ctx context.Context, id int64) (*models.LearningCourse, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.LearningCourse]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Course tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func lessonRow(ctx context.Context, id int64) (*models.LearningLesson, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.LearningLesson]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Lesson tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
