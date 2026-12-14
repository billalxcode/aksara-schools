package school

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

var assessmentTypes = []string{"formative", "summative", "quiz", "midterm", "final", "practical", "project", "remedial", "makeup", "custom"}

type assessmentIndexQuery struct {
	ClassID      int64 `json:"class_id"`
	TermID       int64 `json:"term_id"`
	AssessmentID int64 `json:"assessment_id"`
}

// AssessmentForm is the create body for an assessment.
type AssessmentForm struct {
	ClassID    int64  `json:"class_id"`
	SubjectID  int64  `json:"subject_id"`
	TeacherID  int64  `json:"teacher_id"`
	TermID     *int64 `json:"term_id"`
	CategoryID *int64 `json:"category_id"`
	Title      string `json:"title"`
	Type       string `json:"type"`
	MaxScore   string `json:"max_score"`
}

// Rules validates the assessment body.
func (f *AssessmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Type, rule.Required, rule.In(assessmentTypes...)),
		rule.Field(&f.MaxScore, rule.Required),
	)
}

// ScoreForm carries the whole grid as student ID to score text.
type ScoreForm struct {
	Scores map[string]string `json:"scores"`
}

// Assessments renders the assessment list and score grid.
func Assessments(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params assessmentIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	classes, err := model.Query[academicsmodels.Class]().WhereEq("school_id", school.ID).OrderBy("display_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	selectedClass := params.ClassID
	if selectedClass == 0 && len(classes) > 0 {
		selectedClass = classes[0].ID
	}

	terms, err := model.Query[academicsmodels.Term]().WhereEq("school_id", school.ID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := model.Query[academicsmodels.Subject]().WhereEq("school_id", school.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	teachers, err := model.Query[peoplemodels.Teacher]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusActive).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	categories, err := model.Query[learningmodels.AssessmentCategory]().WhereEq("school_id", school.ID).OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[learningmodels.Assessment]().WhereEq("school_id", school.ID)
	if selectedClass != 0 {
		query = query.WhereEq("class_id", selectedClass)
	}
	if params.TermID != 0 {
		query = query.WhereEq("term_id", params.TermID)
	}
	assessmentRows, err := query.With("subject", "category").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	selectedAssessment := params.AssessmentID
	if selectedAssessment == 0 && len(assessmentRows) > 0 {
		selectedAssessment = assessmentRows[0].ID
	}

	assessments := make([]inertia.Props, 0, len(assessmentRows))
	var selected learningmodels.Assessment
	for _, assessment := range assessmentRows {
		if assessment.ID == selectedAssessment {
			selected = assessment
		}
		item := inertia.Props{
			"id":       assessment.ID,
			"title":    assessment.Title,
			"type":     assessment.Type,
			"maxScore": assessment.MaxScore.String(),
			"status":   assessment.Status,
		}
		if assessment.Subject != nil {
			item["subject"] = assessment.Subject.Name
		}
		if assessment.Category != nil {
			item["category"] = assessment.Category.Name
		}
		assessments = append(assessments, item)
	}

	roster := make([]inertia.Props, 0)
	stats := inertia.Props{"assessments": len(assessments), "average": "0", "graded": 0, "maxScore": "0"}
	if selected.ID != 0 {
		students, err := model.Query[peoplemodels.Student]().
			WhereEq("class_id", selected.ClassID).
			WhereEq("status", peoplemodels.StudentStatusActive).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		scoreRows, err := model.Query[learningmodels.AssessmentScore]().WhereEq("assessment_id", selected.ID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		byStudent := make(map[int64]*numeric.Decimal, len(scoreRows))
		total := numeric.Decimal{}
		graded := 0
		for _, score := range scoreRows {
			if score.Score == nil {
				continue
			}
			byStudent[score.StudentID] = score.Score
			total = total.Add(*score.Score)
			graded++
		}
		average := "0"
		if graded > 0 {
			average = total.Div(numeric.FromInt(int64(graded)), 2).Round(2).String()
		}

		for _, student := range students {
			item := inertia.Props{"id": student.ID, "name": student.Name, "nis": student.NIS}
			if score, ok := byStudent[student.ID]; ok {
				item["score"] = score.String()
			}
			roster = append(roster, item)
		}

		stats = inertia.Props{
			"assessments": len(assessments),
			"average":     average,
			"graded":      graded,
			"maxScore":    selected.MaxScore.String(),
			"title":       selected.Title,
			"status":      selected.Status,
		}
	}

	return inertia.Render("School/Admin/Academics/Assessments/Index", inertia.Props{
		"classes":     classes,
		"terms":       terms,
		"subjects":    subjects,
		"teachers":    teachers,
		"categories":  categories,
		"assessments": assessments,
		"roster":      roster,
		"filters":     inertia.Props{"classId": selectedClass, "termId": params.TermID, "assessmentId": selectedAssessment},
		"stats":       stats,
	})
}

// StoreAssessment creates an assessment for the school.
func StoreAssessment(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	form, err := r.Validate[AssessmentForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ClassID == 0 {
		return fieldError("class_id", "Kelas wajib dipilih.")
	}
	if form.SubjectID == 0 {
		return fieldError("subject_id", "Mapel wajib dipilih.")
	}
	if form.TeacherID == 0 {
		return fieldError("teacher_id", "Guru wajib dipilih.")
	}
	if _, err := model.Query[academicsmodels.Class]().WhereEq("id", form.ClassID).WhereEq("school_id", school.ID).First(r); err != nil {
		if db.IsNotFound(err) {
			return fieldError("class_id", "Kelas tidak ditemukan.")
		}

		return web.Fail(err)
	}
	if _, err := model.Query[academicsmodels.Subject]().WhereEq("id", form.SubjectID).WhereEq("school_id", school.ID).First(r); err != nil {
		if db.IsNotFound(err) {
			return fieldError("subject_id", "Mapel tidak ditemukan.")
		}

		return web.Fail(err)
	}
	if _, err := model.Query[peoplemodels.Teacher]().WhereEq("id", form.TeacherID).WhereEq("school_id", school.ID).First(r); err != nil {
		if db.IsNotFound(err) {
			return fieldError("teacher_id", "Guru tidak ditemukan.")
		}

		return web.Fail(err)
	}

	maxScore, err := numeric.Parse(strings.TrimSpace(form.MaxScore))
	if err != nil {
		return fieldError("max_score", "Skor maksimum harus angka.")
	}

	assessment, err := learning.CreateAssessment(r, learning.AssessmentInput{
		ClassID:    form.ClassID,
		SubjectID:  form.SubjectID,
		TeacherID:  form.TeacherID,
		TermID:     form.TermID,
		CategoryID: form.CategoryID,
		Title:      form.Title,
		Type:       learningmodels.AssessmentType(form.Type),
		MaxScore:   maxScore,
	})
	if err != nil {
		var webErr *web.Error
		if errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity {
			return fieldError("title", webErr.Message)
		}

		return web.Fail(err)
	}

	return web.RedirectRoute("school.assessments.index", "class_id", assessment.ClassID, "assessment_id", assessment.ID).
		With("status", "Asesmen berhasil dibuat.")
}

// PublishAssessment releases an assessment for scoring.
func PublishAssessment(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("assessment"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := learning.PublishAssessment(r, id); err != nil {
		var webErr *web.Error
		if errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity {
			return web.Back().With("error", webErr.Message)
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Asesmen diterbitkan.")
}

// SaveScores stores the submitted grid in one transaction.
func SaveScores(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("assessment"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[ScoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	var graderID *int64
	if user := models.CurrentUser(r); user != nil {
		graderID = &user.ID
	}

	saved := 0
	err = db.Transaction(r, func(ctx context.Context) error {
		for key, raw := range form.Scores {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}

			studentID, err := strconv.ParseInt(key, 10, 64)
			if err != nil {
				return web.Errorf(http.StatusUnprocessableEntity, "ID siswa tidak valid.")
			}
			score, err := numeric.Parse(raw)
			if err != nil {
				return web.Errorf(http.StatusUnprocessableEntity, "Nilai harus angka.")
			}

			if _, err := learning.RecordScore(ctx, id, studentID, score, graderID); err != nil {
				return err
			}
			saved++
		}

		return nil
	})
	if err != nil {
		var webErr *web.Error
		if errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity {
			return fieldError("scores", webErr.Message)
		}

		return web.Fail(err)
	}

	return web.Back().With("status", fmt.Sprintf("%d nilai disimpan.", saved))
}
