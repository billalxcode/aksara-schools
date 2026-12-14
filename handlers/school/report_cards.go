package school

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

type reportCardIndexQuery struct {
	ClassID int64 `json:"class_id"`
	TermID  int64 `json:"term_id"`
}

// GenerateReportCardForm names one student and term.
type GenerateReportCardForm struct {
	StudentID int64 `json:"student_id"`
	TermID    int64 `json:"term_id"`
}

// Rules has no declarative rules; IDs are checked in the handler.
func (f *GenerateReportCardForm) Rules() validation.Rules {
	return validation.Rules{}
}

// GenerateAllReportCardsForm names a class and term.
type GenerateAllReportCardsForm struct {
	ClassID int64 `json:"class_id"`
	TermID  int64 `json:"term_id"`
}

// Rules has no declarative rules; IDs are checked in the handler.
func (f *GenerateAllReportCardsForm) Rules() validation.Rules {
	return validation.Rules{}
}

// ReportCards renders the class report card status table.
func ReportCards(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params reportCardIndexQuery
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
	selectedTerm := params.TermID
	if selectedTerm == 0 && len(terms) > 0 {
		selectedTerm = terms[0].ID
	}

	students := make([]peoplemodels.Student, 0)
	if selectedClass != 0 {
		students, err = model.Query[peoplemodels.Student]().
			WhereEq("class_id", selectedClass).
			WhereEq("status", peoplemodels.StudentStatusActive).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	byStudent := map[int64]learningmodels.ReportCard{}
	if len(students) > 0 && selectedTerm != 0 {
		studentIDs := make([]int64, len(students))
		for i, student := range students {
			studentIDs[i] = student.ID
		}

		cards, err := model.Query[learningmodels.ReportCard]().
			WhereEq("school_id", school.ID).
			WhereIn("student_id", studentIDs).
			WhereEq("term_id", selectedTerm).
			With("lines").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, card := range cards {
			byStudent[card.StudentID] = card
		}
	}

	rows := make([]inertia.Props, 0, len(students))
	generated, published := 0, 0
	for _, student := range students {
		item := inertia.Props{"studentId": student.ID, "name": student.Name, "nis": student.NIS, "status": "missing", "lines": 0, "average": "0"}
		if card, ok := byStudent[student.ID]; ok {
			generated++
			if card.Status == learningmodels.ReportCardStatusPublished {
				published++
			}
			item["reportCardId"] = card.ID
			item["status"] = card.Status
			item["lines"] = len(card.Lines)
			item["average"] = averageOfReportLines(card.Lines)
			if card.PublishedAt != nil {
				item["publishedAt"] = card.PublishedAt.Format(time.RFC3339)
			}
		}
		rows = append(rows, item)
	}

	return inertia.Render("School/Admin/Academics/ReportCards/Index", inertia.Props{
		"classes": classes,
		"terms":   terms,
		"rows":    rows,
		"filters": inertia.Props{"classId": selectedClass, "termId": selectedTerm},
		"stats": inertia.Props{
			"students":  len(students),
			"generated": generated,
			"published": published,
			"missing":   len(students) - generated,
		},
	})
}

// GenerateReportCard builds one student's draft report card.
func GenerateReportCard(r *web.Request) *web.Response {
	form, err := r.Validate[GenerateReportCardForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.StudentID == 0 {
		return fieldError("student_id", "Siswa wajib dipilih.")
	}
	if form.TermID == 0 {
		return fieldError("term_id", "Semester wajib dipilih.")
	}

	if _, err := learning.GenerateReportCard(r, form.StudentID, form.TermID, currentUserID(r)); err != nil {
		if isUnprocessable(err) {
			return fieldError("student_id", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Rapor dibuat.")
}

// GenerateAllReportCards builds drafts for every active student of a class.
func GenerateAllReportCards(r *web.Request) *web.Response {
	form, err := r.Validate[GenerateAllReportCardsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ClassID == 0 || form.TermID == 0 {
		return fieldError("class_id", "Kelas dan semester wajib dipilih.")
	}

	students, err := model.Query[peoplemodels.Student]().
		WhereEq("class_id", form.ClassID).
		WhereEq("status", peoplemodels.StudentStatusActive).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	userID := currentUserID(r)
	created, failed := 0, 0
	for _, student := range students {
		if _, err := learning.GenerateReportCard(r, student.ID, form.TermID, userID); err != nil {
			failed++

			continue
		}
		created++
	}

	return web.Back().With("status", fmt.Sprintf("%d rapor dibuat, %d gagal.", created, failed))
}

// PublishReportCard releases one report card.
func PublishReportCard(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("report_card"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := learning.PublishReportCard(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Rapor dipublikasikan.")
}

// ShowReportCard previews one report card with its subject lines.
func ShowReportCard(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	id, err := strconv.ParseInt(r.PathValue("report_card"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	card, err := model.Query[learningmodels.ReportCard]().
		WhereEq("id", id).
		WhereEq("school_id", school.ID).
		With("student", "class", "term", "lines").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	subjects, err := model.Query[academicsmodels.Subject]().WhereEq("school_id", school.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjectNames := make(map[int64]string, len(subjects))
	for _, subject := range subjects {
		subjectNames[subject.ID] = subject.Name
	}

	lines := make([]inertia.Props, 0, len(card.Lines))
	for _, line := range card.Lines {
		item := inertia.Props{"id": line.ID, "subject": subjectNames[line.SubjectID]}
		if line.NumericScore != nil {
			item["numericScore"] = line.NumericScore.String()
		}
		if line.LetterGrade != nil {
			item["letterGrade"] = *line.LetterGrade
		}
		if line.Competency != nil {
			item["competency"] = *line.Competency
		}
		if line.Narrative != nil {
			item["narrative"] = *line.Narrative
		}
		lines = append(lines, item)
	}

	student := ""
	if card.Student != nil {
		student = card.Student.Name
	}

	return inertia.Render("School/Admin/Academics/ReportCards/Show", inertia.Props{
		"card": inertia.Props{
			"id":          card.ID,
			"status":      card.Status,
			"student":     student,
			"publishedAt": formatOptionalTime(card.PublishedAt),
			"generatedAt": formatOptionalTime(card.GeneratedAt),
		},
		"lines": lines,
	})
}

func averageOfReportLines(lines []learningmodels.ReportCardLine) string {
	total := numeric.Decimal{}
	count := 0
	for _, line := range lines {
		if line.NumericScore == nil {
			continue
		}
		total = total.Add(*line.NumericScore)
		count++
	}
	if count == 0 {
		return "0"
	}

	return total.Div(numeric.FromInt(int64(count)), 2).Round(2).String()
}

func currentUserID(r *web.Request) *int64 {
	if user := models.CurrentUser(r); user != nil {
		return &user.ID
	}

	return nil
}

func isUnprocessable(err error) bool {
	var webErr *web.Error

	return errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity
}

func unprocessableMessage(err error) string {
	var webErr *web.Error
	if errors.As(err, &webErr) {
		return webErr.Message
	}

	return err.Error()
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.Format(time.RFC3339)
}
