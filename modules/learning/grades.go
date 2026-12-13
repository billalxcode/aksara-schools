package learning

import (
	"context"
	"net/http"
	"strings"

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

// PermissionGradesManage guards final grade entries.
const PermissionGradesManage = "learning.grades.manage"

// GradeInput describes a final grade entry.
type GradeInput struct {
	StudentID    int64
	SubjectID    int64
	TermID       *int64
	NumericScore *numeric.Decimal
	LetterGrade  string
	Competency   string
	Narrative    string
	EnteredBy    *int64
}

// ComputeSubjectAverage returns the mean percentage of a student's scores on
// the subject's assessments. The second result is false when nothing is scored.
func ComputeSubjectAverage(ctx context.Context, studentID, subjectID int64, termID *int64) (numeric.Decimal, bool, error) {
	var zero numeric.Decimal

	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return zero, false, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return zero, false, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return zero, false, err
	}

	if _, err := model.Query[academicsmodels.Subject]().WhereEq("id", subjectID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return zero, false, web.Errorf(http.StatusNotFound, "Mapel tidak ditemukan.")
		}

		return zero, false, err
	}

	if termID != nil {
		if _, err := model.Query[academicsmodels.Term]().WhereEq("id", *termID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return zero, false, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
			}

			return zero, false, err
		}
	}

	query := model.Query[models.Assessment]().WhereEq("school_id", schoolID).WhereEq("subject_id", subjectID)
	if termID != nil {
		query = query.WhereEq("term_id", *termID)
	}
	assessments, err := query.Get(ctx)
	if err != nil {
		return zero, false, err
	}
	if len(assessments) == 0 {
		return zero, false, nil
	}

	byID := make(map[int64]models.Assessment, len(assessments))
	ids := make([]int64, len(assessments))
	for i, assessment := range assessments {
		byID[assessment.ID] = assessment
		ids[i] = assessment.ID
	}

	scores, err := model.Query[models.AssessmentScore]().
		WhereEq("student_id", student.ID).
		WhereIn("assessment_id", ids).
		Get(ctx)
	if err != nil {
		return zero, false, err
	}

	total := zero
	count := 0
	for _, score := range scores {
		if score.Score == nil {
			continue
		}
		assessment, ok := byID[score.AssessmentID]
		if !ok || assessment.MaxScore.IsZero() {
			continue
		}

		percentage := score.Score.Div(assessment.MaxScore, 6).Mul(numeric.FromInt(100))
		total = total.Add(percentage)
		count++
	}
	if count == 0 {
		return zero, false, nil
	}

	return total.Div(numeric.FromInt(int64(count)), 2).Round(2), true, nil
}

// SaveGradeEntry upserts a final grade and clears empty fields.
func SaveGradeEntry(ctx context.Context, in GradeInput) (*models.GradeEntry, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", in.StudentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	if _, err := model.Query[academicsmodels.Subject]().WhereEq("id", in.SubjectID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Mapel tidak ditemukan.")
		}

		return nil, err
	}

	if in.TermID != nil {
		if _, err := model.Query[academicsmodels.Term]().WhereEq("id", *in.TermID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
			}

			return nil, err
		}
	}

	var numericPtr *numeric.Decimal
	if in.NumericScore != nil {
		if in.NumericScore.Sign() < 0 || in.NumericScore.Cmp(numeric.FromInt(100)) > 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nilai numerik harus 0 sampai 100.")
		}
		value := *in.NumericScore
		numericPtr = &value
	}

	letter := strings.TrimSpace(in.LetterGrade)
	if len(letter) > 5 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Huruf nilai maksimal 5 karakter.")
	}
	var letterPtr *string
	if letter != "" {
		letterPtr = &letter
	}

	competency := strings.TrimSpace(in.Competency)
	if len(competency) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kompetensi maksimal 50 karakter.")
	}
	var competencyPtr *string
	if competency != "" {
		competencyPtr = &competency
	}

	narrative := strings.TrimSpace(in.Narrative)
	if len(narrative) > 2000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Narasi maksimal 2000 karakter.")
	}
	var narrativePtr *string
	if narrative != "" {
		narrativePtr = &narrative
	}

	if numericPtr == nil && letterPtr == nil && competencyPtr == nil && narrativePtr == nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi minimal satu nilai atau catatan.")
	}

	values := db.Values{
		"numeric_score": numericPtr,
		"letter_grade":  letterPtr,
		"competency":    competencyPtr,
		"narrative":     narrativePtr,
		"entered_by":    in.EnteredBy,
	}

	existing, err := gradeRow(ctx, student.ID, in.SubjectID, in.TermID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if err := model.Update(ctx, existing, values); err != nil {
			return nil, err
		}

		return existing, nil
	}

	row := &models.GradeEntry{
		SchoolID:     schoolID,
		StudentID:    student.ID,
		SubjectID:    in.SubjectID,
		TermID:       in.TermID,
		NumericScore: numericPtr,
		LetterGrade:  letterPtr,
		Competency:   competencyPtr,
		Narrative:    narrativePtr,
		Status:       models.GradeStatusDraft,
		EnteredBy:    in.EnteredBy,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// PublishGradeEntry releases a draft grade.
func PublishGradeEntry(ctx context.Context, id int64) (*models.GradeEntry, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.GradeEntry]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Nilai tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status == models.GradeStatusPublished {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nilai sudah dipublikasikan.")
	}

	if err := model.Update(ctx, &row, db.Values{
		"status":       models.GradeStatusPublished,
		"published_at": date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return &row, nil
}

// GradeEntries lists a student's grade entries, newest first.
func GradeEntries(ctx context.Context, studentID int64) ([]models.GradeEntry, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.GradeEntry]().WhereEq("student_id", student.ID).OrderByDesc("id").Get(ctx)
}

func gradeRow(ctx context.Context, studentID, subjectID int64, termID *int64) (*models.GradeEntry, error) {
	query := model.Query[models.GradeEntry]().WhereEq("student_id", studentID).WhereEq("subject_id", subjectID)
	if termID == nil {
		query = query.WhereNull("term_id")
	} else {
		query = query.WhereEq("term_id", *termID)
	}

	row, err := query.First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &row, nil
}
