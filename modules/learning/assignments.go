package learning

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	documentsmodels "app/modules/documents/models"
	"app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

// PermissionAssignmentsManage guards creating, publishing, and grading assignments.
const PermissionAssignmentsManage = "learning.assignments.manage"

// AssignmentInput describes an assignment.
type AssignmentInput struct {
	ClassID      int64
	SubjectID    int64
	TeacherID    int64
	TermID       *int64
	Title        string
	Instructions string
	AssignedOn   date.Date
	DueAt        time.Time
	MaxScore     *numeric.Decimal
}

// SubmissionInput describes one student's submission.
type SubmissionInput struct {
	AssignmentID int64
	StudentID    int64
	Content      string
	Link         string
	FileID       *int64
}

// CreateAssignment stores a draft assignment for the school in ctx.
func CreateAssignment(ctx context.Context, in AssignmentInput) (*models.Assignment, error) {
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

	instructions := strings.TrimSpace(in.Instructions)
	if len(instructions) > 10000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Instruksi maksimal 10000 karakter.")
	}
	var instructionsPtr *string
	if instructions != "" {
		instructionsPtr = &instructions
	}

	if in.AssignedOn.IsZero() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal pemberian wajib diisi.")
	}
	if in.DueAt.IsZero() || !in.DueAt.After(in.AssignedOn.In(time.UTC)) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Batas pengumpulan harus setelah tanggal pemberian.")
	}

	if in.MaxScore != nil {
		if in.MaxScore.Sign() <= 0 || in.MaxScore.Cmp(numeric.MustParse("9999.99")) > 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Skor maksimum harus lebih dari 0 dan maksimal 9999.99.")
		}
	}

	row := &models.Assignment{
		SchoolID:     schoolID,
		ClassID:      class.ID,
		SubjectID:    in.SubjectID,
		TeacherID:    teacher.ID,
		TermID:       in.TermID,
		Title:        title,
		Instructions: instructionsPtr,
		AssignedOn:   in.AssignedOn,
		DueAt:        in.DueAt.UTC(),
		MaxScore:     in.MaxScore,
		Status:       models.AssignmentStatusDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// PublishAssignment opens a draft assignment to submissions.
func PublishAssignment(ctx context.Context, id int64) (*models.Assignment, error) {
	row, err := assignmentRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.AssignmentStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tugas tidak dapat diterbitkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.AssignmentStatusPublished}); err != nil {
		return nil, err
	}

	return row, nil
}

// Assignments lists the school's assignments, optionally for one class,
// newest first.
func Assignments(ctx context.Context, classID int64) ([]models.Assignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Assignment]().WhereEq("school_id", schoolID)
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

// SubmitAssignment stores a student's work, marking it late after the due
// time. A graded submission cannot be changed.
func SubmitAssignment(ctx context.Context, in SubmissionInput) (*models.AssignmentSubmission, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	assignment, err := model.Query[models.Assignment]().WhereEq("id", in.AssignmentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tugas tidak ditemukan.")
		}

		return nil, err
	}
	if assignment.Status != models.AssignmentStatusPublished {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tugas tidak dibuka.")
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", in.StudentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	enrolled, err := model.Query[peoplemodels.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("class_id", assignment.ClassID).
		WhereNull("ended_on").
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa tidak terdaftar aktif di kelas ini.")
	}

	content := strings.TrimSpace(in.Content)
	if len(content) > 20000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jawaban maksimal 20000 karakter.")
	}
	link := strings.TrimSpace(in.Link)
	if len(link) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Link maksimal 255 karakter.")
	}
	if content == "" && link == "" && in.FileID == nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi minimal satu dari jawaban, link, atau file.")
	}
	if in.FileID != nil {
		if _, err := model.Query[documentsmodels.File]().WhereEq("id", *in.FileID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "File tidak ditemukan.")
			}

			return nil, err
		}
	}

	now := date.Now(ctx).UTC()
	status := models.SubmissionStatusSubmitted
	if now.After(assignment.DueAt) {
		status = models.SubmissionStatusLate
	}

	var contentPtr, linkPtr *string
	if content != "" {
		contentPtr = &content
	}
	if link != "" {
		linkPtr = &link
	}

	existing, err := model.Query[models.AssignmentSubmission]().
		WhereEq("assignment_id", assignment.ID).
		WhereEq("student_id", student.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		if existing.Status == models.SubmissionStatusGraded {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Submission sudah dinilai.")
		}
		if err := model.Update(ctx, &existing, db.Values{
			"content":      contentPtr,
			"link":         linkPtr,
			"file_id":      in.FileID,
			"submitted_at": now,
			"status":       status,
		}); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.AssignmentSubmission{
		SchoolID:     schoolID,
		AssignmentID: assignment.ID,
		StudentID:    student.ID,
		Content:      contentPtr,
		Link:         linkPtr,
		FileID:       in.FileID,
		SubmittedAt:  now,
		Status:       status,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// Submissions lists an assignment's submissions.
func Submissions(ctx context.Context, assignmentID int64) ([]models.AssignmentSubmission, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	if _, err := model.Query[models.Assignment]().Where("id", "=", assignmentID).Where("school_id", "=", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tugas tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.AssignmentSubmission]().WhereEq("assignment_id", assignmentID).OrderBy("id").Get(ctx)
}

// GradeSubmission records a score and feedback.
func GradeSubmission(ctx context.Context, submissionID int64, score numeric.Decimal, feedback string, gradedBy *int64) (*models.AssignmentSubmission, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	submission, err := model.Query[models.AssignmentSubmission]().WhereEq("id", submissionID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Submission tidak ditemukan.")
		}

		return nil, err
	}

	if score.Sign() < 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Skor tidak boleh negatif.")
	}

	assignment, err := model.Query[models.Assignment]().Where("id", "=", submission.AssignmentID).First(ctx)
	if err != nil {
		return nil, err
	}
	if assignment.MaxScore != nil && score.Cmp(*assignment.MaxScore) > 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Skor melebihi skor maksimum.")
	}

	feedback = strings.TrimSpace(feedback)
	if len(feedback) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Feedback maksimal 5000 karakter.")
	}
	var feedbackPtr *string
	if feedback != "" {
		feedbackPtr = &feedback
	}

	now := date.Now(ctx).UTC()
	if err := model.Update(ctx, &submission, db.Values{
		"score":     score,
		"feedback":  feedbackPtr,
		"status":    models.SubmissionStatusGraded,
		"graded_by": gradedBy,
		"graded_at": now,
	}); err != nil {
		return nil, err
	}

	return &submission, nil
}

func assignmentRow(ctx context.Context, id int64) (*models.Assignment, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.Assignment]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tugas tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
