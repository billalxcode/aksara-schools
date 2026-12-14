package school

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
	schedmodels "app/modules/scheduling/models"
)

type classIndexQuery struct {
	AcademicYearID int64  `json:"academic_year_id"`
	GradeLevelID   int64  `json:"grade_level_id"`
	Search         string `json:"search"`
}

// ClassForm is the create body for a class.
type ClassForm struct {
	AcademicYearID int64  `json:"academic_year_id"`
	GradeLevelID   int64  `json:"grade_level_id"`
	TrackID        *int64 `json:"track_id"`
	Section        string `json:"section"`
	Code           string `json:"code"`
	DisplayName    string `json:"display_name"`
	Capacity       int    `json:"capacity"`
}

// Rules validates the class body.
func (f *ClassForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Section, rule.Required, rule.Max(10)),
		rule.Field(&f.Code, rule.Required, rule.Max(30)),
		rule.Field(&f.DisplayName, rule.Max(100)),
		rule.Field(&f.Capacity, rule.Required, rule.Min(1), rule.Max(200)),
	)
}

// Classes renders the class cards with capacity and student counts.
func Classes(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params classIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	years, err := model.Query[academicsmodels.AcademicYear]().WhereEq("school_id", school.ID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	selectedYear := params.AcademicYearID
	if selectedYear == 0 {
		for _, year := range years {
			if year.Status == academicsmodels.AcademicYearStatusActive {
				selectedYear = year.ID

				break
			}
		}
	}
	if selectedYear == 0 && len(years) > 0 {
		selectedYear = years[0].ID
	}

	grades, err := model.Query[academicsmodels.GradeLevel]().WhereEq("school_id", school.ID).OrderBy("sequence").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tracks, err := model.Query[academicsmodels.Track]().WhereEq("school_id", school.ID).OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[academicsmodels.Class]().WhereEq("school_id", school.ID)
	if selectedYear != 0 {
		query = query.WhereEq("academic_year_id", selectedYear)
	}
	if params.GradeLevelID != 0 {
		query = query.WhereEq("grade_level_id", params.GradeLevelID)
	}
	if search := strings.TrimSpace(params.Search); search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(display_name ILIKE ? OR code ILIKE ?)", like, like)
	}

	classRows, err := query.With("grade_level", "track", "academic_year").OrderBy("display_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	classes := make([]inertia.Props, 0, len(classRows))
	totalCapacity, totalStudents := 0, 0
	for _, class := range classRows {
		students, err := model.Query[peoplemodels.Student]().
			WhereEq("class_id", class.ID).
			WhereEq("status", peoplemodels.StudentStatusActive).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}

		totalCapacity += class.Capacity
		totalStudents += students
		classes = append(classes, inertia.Props{
			"id":          class.ID,
			"displayName": class.DisplayName,
			"code":        class.Code,
			"section":     class.Section,
			"capacity":    class.Capacity,
			"students":    students,
			"status":      class.Status,
			"grade":       classGrade(class),
			"track":       classTrack(class),
			"year":        classYear(class),
		})
	}

	return inertia.Render("School/Admin/Academics/Classes/Index", inertia.Props{
		"classes": classes,
		"years":   years,
		"grades":  grades,
		"tracks":  tracks,
		"filters": inertia.Props{
			"academicYearId": selectedYear,
			"gradeLevelId":   params.GradeLevelID,
			"search":         params.Search,
		},
		"stats": inertia.Props{
			"classes":        len(classes),
			"capacity":       totalCapacity,
			"students":       totalStudents,
			"fillPercentage": fillPercentage(totalStudents, totalCapacity),
		},
	})
}

// StoreClass creates a class in the current school.
func StoreClass(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	form, err := r.Validate[ClassForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.AcademicYearID == 0 {
		return fieldError("academic_year_id", "Tahun ajaran wajib dipilih.")
	}
	if form.GradeLevelID == 0 {
		return fieldError("grade_level_id", "Jenjang wajib dipilih.")
	}
	if _, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", form.AcademicYearID).WhereEq("school_id", school.ID).First(r); err != nil {
		if db.IsNotFound(err) {
			return fieldError("academic_year_id", "Tahun ajaran tidak ditemukan.")
		}

		return web.Fail(err)
	}
	if _, err := model.Query[academicsmodels.GradeLevel]().WhereEq("id", form.GradeLevelID).WhereEq("school_id", school.ID).First(r); err != nil {
		if db.IsNotFound(err) {
			return fieldError("grade_level_id", "Jenjang tidak ditemukan.")
		}

		return web.Fail(err)
	}
	if form.TrackID != nil {
		if _, err := model.Query[academicsmodels.Track]().WhereEq("id", *form.TrackID).WhereEq("school_id", school.ID).First(r); err != nil {
			if db.IsNotFound(err) {
				return fieldError("track_id", "Track tidak ditemukan.")
			}

			return web.Fail(err)
		}
	}

	class, err := academics.CreateClass(r, academics.ClassInput{
		AcademicYearID: form.AcademicYearID,
		GradeLevelID:   form.GradeLevelID,
		TrackID:        form.TrackID,
		Section:        form.Section,
		Code:           form.Code,
		DisplayName:    form.DisplayName,
		Capacity:       form.Capacity,
	})
	if err != nil {
		var webErr *web.Error
		if errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity {
			return fieldError("code", "Kode kelas atau kombinasi section sudah dipakai.")
		}

		return web.Fail(err)
	}

	return web.RedirectRoute("school.classes.show", "class", class.ID).With("status", "Kelas berhasil dibuat.")
}

// ShowClass renders one class with its roster, schedule, and subject summary.
func ShowClass(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	id, err := strconv.ParseInt(r.PathValue("class"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	class, err := model.Query[academicsmodels.Class]().
		WhereEq("id", id).
		WhereEq("school_id", school.ID).
		With("grade_level", "track", "academic_year").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	students, err := model.Query[peoplemodels.Student]().
		WhereEq("class_id", class.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	schedules, err := model.Query[schedmodels.Schedule]().
		WhereEq("class_id", class.ID).
		With("subject", "period").
		OrderBy("day_of_week").
		OrderBy("period_id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	teacherIDs := make([]int64, 0, len(schedules))
	for _, entry := range schedules {
		teacherIDs = append(teacherIDs, entry.TeacherID)
	}
	teacherNames := map[int64]string{}
	if len(teacherIDs) > 0 {
		teachers, err := model.Query[peoplemodels.Teacher]().WhereIn("id", teacherIDs).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, teacher := range teachers {
			teacherNames[teacher.ID] = teacher.Name
		}
	}

	type subjectSummary struct {
		id      int64
		name    string
		teacher string
		periods int
	}
	bySubject := map[int64]*subjectSummary{}
	for _, entry := range schedules {
		if entry.Subject == nil {
			continue
		}
		summary, ok := bySubject[entry.SubjectID]
		if !ok {
			summary = &subjectSummary{id: entry.SubjectID, name: entry.Subject.Name, teacher: teacherNames[entry.TeacherID]}
			bySubject[entry.SubjectID] = summary
		}
		summary.periods++
	}
	ordered := make([]*subjectSummary, 0, len(bySubject))
	for _, summary := range bySubject {
		ordered = append(ordered, summary)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].name < ordered[j].name })

	subjects := make([]inertia.Props, 0, len(ordered))
	for _, summary := range ordered {
		subjects = append(subjects, inertia.Props{
			"id": summary.id, "name": summary.name, "teacher": summary.teacher, "periods": summary.periods,
		})
	}

	scheduleProps := make([]inertia.Props, 0, len(schedules))
	for _, entry := range schedules {
		item := inertia.Props{
			"id":        entry.ID,
			"dayOfWeek": entry.DayOfWeek,
			"teacher":   teacherNames[entry.TeacherID],
		}
		if entry.Subject != nil {
			item["subject"] = entry.Subject.Name
		}
		if entry.Period != nil {
			item["period"] = entry.Period.Name
			item["startsAtMinute"] = entry.Period.StartsAtMinute
			item["endsAtMinute"] = entry.Period.EndsAtMinute
		}
		scheduleProps = append(scheduleProps, item)
	}

	return inertia.Render("School/Admin/Academics/Classes/Show", inertia.Props{
		"class": inertia.Props{
			"id":           class.ID,
			"displayName":  class.DisplayName,
			"code":         class.Code,
			"section":      class.Section,
			"capacity":     class.Capacity,
			"status":       class.Status,
			"grade":        classGrade(class),
			"track":        classTrack(class),
			"year":         classYear(class),
			"studentCount": len(students),
			"homeroom":     nil,
		},
		"students": students,
		"schedule": scheduleProps,
		"subjects": subjects,
	})
}

func classGrade(class academicsmodels.Class) string {
	if class.GradeLevel == nil {
		return "-"
	}

	return class.GradeLevel.Name
}

func classTrack(class academicsmodels.Class) string {
	if class.Track == nil {
		return ""
	}

	return class.Track.Name
}

func classYear(class academicsmodels.Class) string {
	if class.AcademicYear == nil {
		return "-"
	}

	return class.AcademicYear.Label
}

func fillPercentage(students, capacity int) int {
	if capacity <= 0 {
		return 0
	}

	percentage := students * 100 / capacity
	if percentage > 100 {
		return 100
	}

	return percentage
}
