package learning

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

// PermissionAssessmentsManage guards assessment setup and scoring.
const PermissionAssessmentsManage = "learning.assessments.manage"

var assessmentKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// CategoryInput describes an assessment category.
type CategoryInput struct {
	Code string
	Name string
}

// AssessmentInput describes an assessment.
type AssessmentInput struct {
	ClassID     int64
	SubjectID   int64
	TeacherID   int64
	TermID      *int64
	CategoryID  *int64
	Title       string
	Type        models.AssessmentType
	MaxScore    numeric.Decimal
	ScheduledAt *time.Time
}

// CreateAssessmentCategory stores a category for the school in ctx.
func CreateAssessmentCategory(ctx context.Context, in CategoryInput) (*models.AssessmentCategory, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !assessmentKeyPattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kategori tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama kategori wajib diisi maksimal 100 karakter.")
	}

	row := &models.AssessmentCategory{SchoolID: schoolID, Code: code, Name: name}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kategori sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// AssessmentCategories lists the school's categories.
func AssessmentCategories(ctx context.Context) ([]models.AssessmentCategory, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.AssessmentCategory]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// CreateAssessment stores a draft assessment for the school in ctx.
func CreateAssessment(ctx context.Context, in AssessmentInput) (*models.Assessment, error) {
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

	if in.CategoryID != nil {
		if _, err := model.Query[models.AssessmentCategory]().WhereEq("id", *in.CategoryID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Kategori tidak ditemukan.")
			}

			return nil, err
		}
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}

	assessmentType := in.Type
	if assessmentType == "" {
		assessmentType = models.AssessmentFormative
	}
	if !assessmentType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe asesmen tidak valid.")
	}

	if in.MaxScore.Sign() <= 0 || in.MaxScore.Cmp(numeric.MustParse("9999.99")) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Skor maksimum harus lebih dari 0 dan maksimal 9999.99.")
	}

	var scheduledAt *time.Time
	if in.ScheduledAt != nil {
		value := in.ScheduledAt.UTC()
		scheduledAt = &value
	}

	row := &models.Assessment{
		SchoolID:    schoolID,
		ClassID:     class.ID,
		SubjectID:   in.SubjectID,
		TeacherID:   teacher.ID,
		TermID:      in.TermID,
		CategoryID:  in.CategoryID,
		Title:       title,
		Type:        assessmentType,
		MaxScore:    in.MaxScore,
		ScheduledAt: scheduledAt,
		Status:      models.AssessmentStatusDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// PublishAssessment opens a draft assessment for scoring.
func PublishAssessment(ctx context.Context, id int64) (*models.Assessment, error) {
	row, err := assessmentRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.AssessmentStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Asesmen tidak dapat diterbitkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.AssessmentStatusPublished}); err != nil {
		return nil, err
	}

	return row, nil
}

// Assessments lists the school's assessments, optionally for one class.
func Assessments(ctx context.Context, classID int64) ([]models.Assessment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Assessment]().WhereEq("school_id", schoolID)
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

// RecordScore stores or replaces a student's score on a published assessment.
func RecordScore(ctx context.Context, assessmentID, studentID int64, score numeric.Decimal, gradedBy *int64) (*models.AssessmentScore, error) {
	assessment, err := assessmentRow(ctx, assessmentID)
	if err != nil {
		return nil, err
	}
	if assessment.Status != models.AssessmentStatusPublished {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Asesmen belum diterbitkan.")
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", assessment.SchoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	enrolled, err := model.Query[peoplemodels.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("class_id", assessment.ClassID).
		WhereNull("ended_on").
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa tidak terdaftar aktif di kelas ini.")
	}

	if score.Sign() < 0 || score.Cmp(assessment.MaxScore) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Skor harus 0 sampai skor maksimum.")
	}

	now := date.Now(ctx).UTC()

	existing, err := model.Query[models.AssessmentScore]().
		WhereEq("assessment_id", assessment.ID).
		WhereEq("student_id", student.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		if err := model.Update(ctx, &existing, db.Values{"score": score, "graded_by": gradedBy, "graded_at": now}); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.AssessmentScore{
		SchoolID:     assessment.SchoolID,
		AssessmentID: assessment.ID,
		StudentID:    student.ID,
		Score:        &score,
		GradedBy:     gradedBy,
		GradedAt:     &now,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// Scores lists an assessment's scores.
func Scores(ctx context.Context, assessmentID int64) ([]models.AssessmentScore, error) {
	assessment, err := assessmentRow(ctx, assessmentID)
	if err != nil {
		return nil, err
	}

	return model.Query[models.AssessmentScore]().WhereEq("assessment_id", assessment.ID).OrderBy("id").Get(ctx)
}

func assessmentRow(ctx context.Context, id int64) (*models.Assessment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.Assessment]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Asesmen tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
