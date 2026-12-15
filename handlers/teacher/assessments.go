package teacher

import (
	"context"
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

	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	schedmodels "app/modules/scheduling/models"
)

type assessmentIndexQuery struct {
	ClassID      int64 `json:"class_id"`
	TermID       int64 `json:"term_id"`
	AssessmentID int64 `json:"assessment_id"`
}

var assessmentTypeOptions = []string{"formative", "summative", "quiz", "midterm", "final", "practical", "project", "remedial", "makeup", "custom"}

// AssessmentForm creates an assessment.
type AssessmentForm struct {
	ClassID    int64  `json:"class_id"`
	SubjectID  int64  `json:"subject_id"`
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
		rule.Field(&f.Type, rule.Required, rule.In(assessmentTypeOptions...)),
		rule.Field(&f.MaxScore, rule.Required),
	)
}

// AssessmentScoreForm saves the grid.
type AssessmentScoreForm struct {
	Scores map[string]string `json:"scores"`
}

// AssessmentsPage renders the teacher's assessments and one score grid.
func AssessmentsPage(r *web.Request) *web.Response {
	teacher, schoolID, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}

	var params assessmentIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	schedules, err := model.Query[schedmodels.Schedule]().WhereEq("school_id", schoolID).WhereEq("teacher_id", teacher.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	classIDs := make([]int64, 0)
	subjectIDs := make([]int64, 0)
	seenClass := map[int64]bool{}
	seenSubject := map[int64]bool{}
	for _, entry := range schedules {
		if !seenClass[entry.ClassID] {
			seenClass[entry.ClassID] = true
			classIDs = append(classIDs, entry.ClassID)
		}
		if !seenSubject[entry.SubjectID] {
			seenSubject[entry.SubjectID] = true
			subjectIDs = append(subjectIDs, entry.SubjectID)
		}
	}

	classOptions := make([]inertia.Props, 0)
	if len(classIDs) > 0 {
		classes, err := model.Query[academicsmodels.Class]().WhereIn("id", classIDs).OrderBy("display_name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, class := range classes {
			classOptions = append(classOptions, inertia.Props{"id": class.ID, "name": class.DisplayName})
		}
	}
	subjectOptions := make([]inertia.Props, 0)
	if len(subjectIDs) > 0 {
		subjects, err := model.Query[academicsmodels.Subject]().WhereIn("id", subjectIDs).OrderBy("name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, subject := range subjects {
			subjectOptions = append(subjectOptions, inertia.Props{"id": subject.ID, "name": subject.Name})
		}
	}

	terms, err := model.Query[academicsmodels.Term]().WhereEq("school_id", schoolID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	categories, err := model.Query[learningmodels.AssessmentCategory]().WhereEq("school_id", schoolID).OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[learningmodels.Assessment]().WhereEq("school_id", schoolID).WhereEq("teacher_id", teacher.ID)
	if params.ClassID != 0 {
		query = query.WhereEq("class_id", params.ClassID)
	}
	if params.TermID != 0 {
		query = query.WhereEq("term_id", params.TermID)
	}
	rows, err := query.With("subject", "category").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	assessments := make([]inertia.Props, 0, len(rows))
	for _, assessment := range rows {
		item := inertia.Props{
			"id": assessment.ID, "title": assessment.Title, "type": assessment.Type,
			"maxScore": assessment.MaxScore.String(), "status": assessment.Status,
		}
		if assessment.Subject != nil {
			item["subject"] = assessment.Subject.Name
		}
		if assessment.Category != nil {
			item["category"] = assessment.Category.Name
		}
		assessments = append(assessments, item)
	}

	selectedID := params.AssessmentID
	if selectedID == 0 && len(rows) > 0 {
		selectedID = rows[0].ID
	}
	var selected learningmodels.Assessment
	for _, assessment := range rows {
		if assessment.ID == selectedID {
			selected = assessment
		}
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

		scores, err := model.Query[learningmodels.AssessmentScore]().WhereEq("assessment_id", selected.ID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		byStudent := map[int64]*numeric.Decimal{}
		total := numeric.Decimal{}
		graded := 0
		for _, score := range scores {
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
			"assessments": len(assessments), "average": average, "graded": graded,
			"maxScore": selected.MaxScore.String(), "title": selected.Title, "status": selected.Status,
		}
	}

	return inertia.Render("Teacher/Assessments/Index", inertia.Props{
		"classes":     classOptions,
		"subjects":    subjectOptions,
		"terms":       terms,
		"categories":  categories,
		"assessments": assessments,
		"roster":      roster,
		"typeOptions": assessmentTypeOptions,
		"filters":     inertia.Props{"classId": params.ClassID, "termId": params.TermID, "assessmentId": selectedID},
		"stats":       stats,
	})
}

// StoreAssessment creates a draft assessment for the linked teacher.
func StoreAssessment(r *web.Request) *web.Response {
	teacher, schoolID, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[AssessmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ClassID == 0 {
		return fieldErrorLocal("class_id", "Kelas wajib dipilih.")
	}
	if form.SubjectID == 0 {
		return fieldErrorLocal("subject_id", "Mapel wajib dipilih.")
	}

	teaches, err := model.Query[schedmodels.Schedule]().
		WhereEq("school_id", schoolID).
		WhereEq("teacher_id", teacher.ID).
		WhereEq("class_id", form.ClassID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !teaches {
		return fieldErrorLocal("class_id", "Anda tidak mengajar kelas ini.")
	}
	maxScore, err := numeric.Parse(strings.TrimSpace(form.MaxScore))
	if err != nil {
		return fieldErrorLocal("max_score", "Skor maksimum harus angka.")
	}

	if _, err := learning.CreateAssessment(r, learning.AssessmentInput{
		ClassID: form.ClassID, SubjectID: form.SubjectID, TeacherID: teacher.ID,
		TermID: form.TermID, CategoryID: form.CategoryID, Title: form.Title,
		Type: learningmodels.AssessmentType(form.Type), MaxScore: maxScore,
	}); err != nil {
		if isUnprocessableLocal(err) {
			return fieldErrorLocal("title", unprocessableMessageLocal(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Asesmen dibuat.")
}

// PublishAssessment opens a draft assessment.
func PublishAssessment(r *web.Request) *web.Response {
	teacher, _, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}
	id, err := strconv.ParseInt(r.PathValue("assessment"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if _, failure := ownedAssessment(r, teacher.ID, id); failure != nil {
		return failure
	}

	if _, err := learning.PublishAssessment(r, id); err != nil {
		if isUnprocessableLocal(err) {
			return web.Back().With("error", unprocessableMessageLocal(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Asesmen diterbitkan.")
}

// SaveAssessmentScores stores the grid in one transaction.
func SaveAssessmentScores(r *web.Request) *web.Response {
	teacher, _, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}
	id, err := strconv.ParseInt(r.PathValue("assessment"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if _, failure := ownedAssessment(r, teacher.ID, id); failure != nil {
		return failure
	}

	form, err := r.Validate[AssessmentScoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	var graderID *int64
	if user := currentUserOf(r); user != nil {
		graderID = &user.ID
	}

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
		}

		return nil
	})
	if err != nil {
		if isUnprocessableLocal(err) {
			return fieldErrorLocal("scores", unprocessableMessageLocal(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Nilai disimpan.")
}

func ownedAssessment(r *web.Request, teacherID, assessmentID int64) (*learningmodels.Assessment, *web.Response) {
	assessment, err := model.Query[learningmodels.Assessment]().
		WhereEq("id", assessmentID).
		WhereEq("teacher_id", teacherID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Abort(http.StatusNotFound)
		}

		return nil, web.Fail(err)
	}

	return &assessment, nil
}
