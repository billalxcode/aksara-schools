package school

import (
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/learning"
	learningmodels "app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

type transcriptIndexQuery struct {
	StudentID      int64 `json:"student_id"`
	AcademicYearID int64 `json:"academic_year_id"`
}

// GenerateTranscriptForm names one student and year.
type GenerateTranscriptForm struct {
	StudentID      int64 `json:"student_id"`
	AcademicYearID int64 `json:"academic_year_id"`
}

// Transcripts renders one student's transcript for a year plus their history.
func Transcripts(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params transcriptIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	students, err := model.Query[peoplemodels.Student]().WhereEq("school_id", school.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	selectedStudent := params.StudentID
	if selectedStudent == 0 && len(students) > 0 {
		selectedStudent = students[0].ID
	}

	years, err := model.Query[academicsmodels.AcademicYear]().WhereEq("school_id", school.ID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	selectedYear := params.AcademicYearID
	if selectedYear == 0 && len(years) > 0 {
		selectedYear = years[0].ID
	}
	yearLabels := make(map[int64]string, len(years))
	for _, year := range years {
		yearLabels[year.ID] = year.Label
	}

	subjects, err := model.Query[academicsmodels.Subject]().WhereEq("school_id", school.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subjectNames := make(map[int64]string, len(subjects))
	for _, subject := range subjects {
		subjectNames[subject.ID] = subject.Name
	}

	var transcript inertia.Props
	if selectedStudent != 0 && selectedYear != 0 {
		card, err := model.Query[learningmodels.Transcript]().
			WhereEq("school_id", school.ID).
			WhereEq("student_id", selectedStudent).
			WhereEq("academic_year_id", selectedYear).
			With("lines").
			First(r)
		if err == nil {
			lines := make([]inertia.Props, 0, len(card.Lines))
			total := numeric.Decimal{}
			scored := 0
			for _, line := range card.Lines {
				item := inertia.Props{"id": line.ID, "subject": subjectNames[line.SubjectID]}
				if line.NumericScore != nil {
					item["numericScore"] = line.NumericScore.String()
					total = total.Add(*line.NumericScore)
					scored++
				}
				if line.LetterGrade != nil {
					item["letterGrade"] = *line.LetterGrade
				}
				if line.Narrative != nil {
					item["narrative"] = *line.Narrative
				}
				lines = append(lines, item)
			}
			average := "0"
			if scored > 0 {
				average = total.Div(numeric.FromInt(int64(scored)), 2).Round(2).String()
			}

			transcript = inertia.Props{
				"id":          card.ID,
				"status":      card.Status,
				"lines":       lines,
				"average":     average,
				"generatedAt": formatOptionalTime(card.GeneratedAt),
				"publishedAt": formatOptionalTime(card.PublishedAt),
			}
		} else if !db.IsNotFound(err) {
			return web.Fail(err)
		}
	}

	history := make([]inertia.Props, 0)
	if selectedStudent != 0 {
		rows, err := model.Query[learningmodels.Transcript]().
			WhereEq("school_id", school.ID).
			WhereEq("student_id", selectedStudent).
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			history = append(history, inertia.Props{
				"id":       row.ID,
				"year":     yearLabels[row.AcademicYearID],
				"status":   row.Status,
				"issuedAt": formatOptionalTime(row.PublishedAt),
			})
		}
	}

	studentOptions := make([]inertia.Props, 0, len(students))
	for _, student := range students {
		studentOptions = append(studentOptions, inertia.Props{"id": student.ID, "name": student.Name, "nis": student.NIS})
	}

	return inertia.Render("School/Admin/Academics/Transcripts/Index", inertia.Props{
		"students":   studentOptions,
		"years":      years,
		"transcript": transcript,
		"history":    history,
		"filters":    inertia.Props{"studentId": selectedStudent, "academicYearId": selectedYear},
	})
}

// GenerateTranscript builds or refreshes a draft transcript.
func GenerateTranscript(r *web.Request) *web.Response {
	form, err := r.Validate[GenerateTranscriptForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.StudentID == 0 {
		return fieldError("student_id", "Siswa wajib dipilih.")
	}
	if form.AcademicYearID == 0 {
		return fieldError("academic_year_id", "Tahun ajaran wajib dipilih.")
	}

	if _, err := learning.GenerateTranscript(r, form.StudentID, form.AcademicYearID, currentUserID(r)); err != nil {
		if isUnprocessable(err) {
			return fieldError("student_id", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Transkrip dibuat.")
}

// PublishTranscript releases one transcript.
func PublishTranscript(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("transcript"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := learning.PublishTranscript(r, id); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Transkrip dipublikasikan.")
}
