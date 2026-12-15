package teacher

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	"app/modules/platform"
)

type assignmentIndexQuery struct {
	AssignmentID int64 `json:"assignment_id"`
}

// AssignmentForm creates an assignment.
type AssignmentForm struct {
	ClassID      int64  `json:"class_id"`
	SubjectID    int64  `json:"subject_id"`
	Title        string `json:"title"`
	Instructions string `json:"instructions"`
	DueAt        string `json:"due_at"`
	MaxScore     string `json:"max_score"`
}

// Rules validates the assignment body.
func (f *AssignmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.DueAt, rule.Required),
	)
}

// GradeForm scores one submission.
type GradeForm struct {
	Score    string `json:"score"`
	Feedback string `json:"feedback"`
}

// Rules validates the grade body.
func (f *GradeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Score, rule.Required),
		rule.Field(&f.Feedback, rule.Max(5000)),
	)
}

// AssignmentsPage renders a teacher's assignments and one submission list.
func AssignmentsPage(r *web.Request) *web.Response {
	teacher, schoolID, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}

	var params assignmentIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	schedules, err := model.Query[learningmodels.Assignment]().
		WhereEq("school_id", schoolID).
		WhereEq("teacher_id", teacher.ID).
		With("class", "subject").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	assignments := make([]inertia.Props, 0, len(schedules))
	for _, assignment := range schedules {
		item := inertia.Props{
			"id": assignment.ID, "title": assignment.Title, "status": assignment.Status,
			"dueAt": assignment.DueAt.Format(time.RFC3339), "maxScore": assignmentMaxScore(assignment),
		}
		if assignment.Class != nil {
			item["class"] = assignment.Class.DisplayName
		}
		if assignment.Subject != nil {
			item["subject"] = assignment.Subject.Name
		}
		assignments = append(assignments, item)
	}

	selectedID := params.AssignmentID
	if selectedID == 0 && len(schedules) > 0 {
		selectedID = schedules[0].ID
	}
	var selectedAssignment learningmodels.Assignment
	for _, assignment := range schedules {
		if assignment.ID == selectedID {
			selectedAssignment = assignment
		}
	}

	submissions := make([]inertia.Props, 0)
	if selectedAssignment.ID != 0 {
		rows, err := model.Query[learningmodels.AssignmentSubmission]().
			WhereEq("assignment_id", selectedAssignment.ID).
			With("student").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, submission := range rows {
			item := inertia.Props{
				"id": submission.ID, "status": submission.Status, "submittedAt": submission.SubmittedAt.Format(time.RFC3339),
			}
			if submission.Student != nil {
				item["student"] = submission.Student.Name
			}
			if submission.Score != nil {
				item["score"] = submission.Score.String()
			}
			if submission.Feedback != nil {
				item["feedback"] = *submission.Feedback
			}
			submissions = append(submissions, item)
		}
	}

	assignmentIDs := make([]int64, len(schedules))
	for i, assignment := range schedules {
		assignmentIDs[i] = assignment.ID
	}
	pending, graded := 0, 0
	if len(assignmentIDs) > 0 {
		pending, err = model.Query[learningmodels.AssignmentSubmission]().
			WhereIn("assignment_id", assignmentIDs).
			WhereIn("status", []learningmodels.SubmissionStatus{learningmodels.SubmissionStatusSubmitted, learningmodels.SubmissionStatusLate}).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		graded, err = model.Query[learningmodels.AssignmentSubmission]().
			WhereIn("assignment_id", assignmentIDs).
			WhereEq("status", learningmodels.SubmissionStatusGraded).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	classIDs := make([]int64, 0)
	seen := map[int64]bool{}
	for _, entry := range schedules {
		if !seen[entry.ClassID] {
			seen[entry.ClassID] = true
			classIDs = append(classIDs, entry.ClassID)
		}
	}
	classRows := make([]academicsmodels.Class, 0)
	if len(classIDs) > 0 {
		classRows, err = model.Query[academicsmodels.Class]().WhereIn("id", classIDs).OrderBy("display_name").Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	classOptions := make([]inertia.Props, 0, len(classRows))
	for _, class := range classRows {
		classOptions = append(classOptions, inertia.Props{"id": class.ID, "name": class.DisplayName})
	}

	subjects, err := model.Query[academicsmodels.Subject]().WhereEq("school_id", schoolID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjectOptions := make([]inertia.Props, 0, len(subjects))
	for _, subject := range subjects {
		subjectOptions = append(subjectOptions, inertia.Props{"id": subject.ID, "name": subject.Name})
	}

	var selected inertia.Props
	if selectedAssignment.ID != 0 {
		selected = inertia.Props{
			"id": selectedAssignment.ID, "title": selectedAssignment.Title, "status": selectedAssignment.Status,
			"dueAt": selectedAssignment.DueAt.Format(time.RFC3339), "maxScore": assignmentMaxScore(selectedAssignment),
		}
		if selectedAssignment.Class != nil {
			selected["class"] = selectedAssignment.Class.DisplayName
		}
		if selectedAssignment.Subject != nil {
			selected["subject"] = selectedAssignment.Subject.Name
		}
		if selectedAssignment.Instructions != nil {
			selected["instructions"] = *selectedAssignment.Instructions
		}
	}

	return inertia.Render("Teacher/Assignments/Index", inertia.Props{
		"assignments": assignments,
		"assignment":  selected,
		"submissions": submissions,
		"classes":     classOptions,
		"subjects":    subjectOptions,
		"filters":     inertia.Props{"assignmentId": selectedID},
		"stats":       inertia.Props{"assignments": len(assignments), "pending": pending, "graded": graded},
	})
}

// StoreAssignment creates a draft assignment.
func StoreAssignment(r *web.Request) *web.Response {
	teacher, _, failure := teacherFromUser(r)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[AssignmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ClassID == 0 {
		return fieldErrorLocal("class_id", "Kelas wajib dipilih.")
	}
	if form.SubjectID == 0 {
		return fieldErrorLocal("subject_id", "Mapel wajib dipilih.")
	}

	location, err := platform.Location(r)
	if err != nil {
		return web.Fail(err)
	}
	dueAt, err := time.ParseInLocation("2006-01-02T15:04", form.DueAt, location)
	if err != nil {
		return fieldErrorLocal("due_at", "Batas pengumpulan tidak valid.")
	}

	var maxScore *numeric.Decimal
	if form.MaxScore != "" {
		parsed, err := numeric.Parse(form.MaxScore)
		if err != nil {
			return fieldErrorLocal("max_score", "Skor maksimum harus angka.")
		}
		maxScore = &parsed
	}

	if _, err := learning.CreateAssignment(r, learning.AssignmentInput{
		ClassID: form.ClassID, SubjectID: form.SubjectID, TeacherID: teacher.ID,
		Title: form.Title, Instructions: form.Instructions, AssignedOn: date.Of(time.Now()), DueAt: dueAt, MaxScore: maxScore,
	}); err != nil {
		if isUnprocessableLocal(err) {
			return fieldErrorLocal("title", unprocessableMessageLocal(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Tugas dibuat.")
}

// PublishAssignment opens a draft.
func PublishAssignment(r *web.Request) *web.Response {
	if _, _, failure := teacherFromUser(r); failure != nil {
		return failure
	}
	id, err := strconv.ParseInt(r.PathValue("assignment"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := learning.PublishAssignment(r, id); err != nil {
		if isUnprocessableLocal(err) {
			return web.Back().With("error", unprocessableMessageLocal(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Tugas diterbitkan.")
}

// GradeSubmission scores one submission.
func GradeSubmission(r *web.Request) *web.Response {
	if _, _, failure := teacherFromUser(r); failure != nil {
		return failure
	}
	id, err := strconv.ParseInt(r.PathValue("submission"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[GradeForm]()
	if err != nil {
		return web.Fail(err)
	}
	score, err := numeric.Parse(form.Score)
	if err != nil {
		return fieldErrorLocal("score", "Skor harus angka.")
	}

	var graderID *int64
	if user := currentUserOf(r); user != nil {
		graderID = &user.ID
	}

	if _, err := learning.GradeSubmission(r, id, score, form.Feedback, graderID); err != nil {
		if isUnprocessableLocal(err) {
			return fieldErrorLocal("score", unprocessableMessageLocal(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Nilai tersimpan.")
}

func assignmentMaxScore(assignment learningmodels.Assignment) string {
	if assignment.MaxScore == nil {
		return ""
	}

	return assignment.MaxScore.String()
}
