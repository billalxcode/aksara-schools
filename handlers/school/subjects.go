package school

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/academics"
	academicsmodels "app/modules/academics/models"
	"app/modules/platform"
)

var subjectTypes = []string{"core", "elective", "track", "religious", "remedial", "enrichment", "extracurricular", "practice", "custom"}

type subjectIndexQuery struct {
	GradeLevelID int64  `json:"grade_level_id"`
	Type         string `json:"type"`
	Search       string `json:"search"`
}

// SubjectForm is the create body for a subject.
type SubjectForm struct {
	Code                 string  `json:"code"`
	Name                 string  `json:"name"`
	ShortName            string  `json:"short_name"`
	Description          string  `json:"description"`
	Type                 string  `json:"type"`
	WeeklyPeriods        int     `json:"weekly_periods"`
	RequiresDoublePeriod bool    `json:"requires_double_period"`
	RequiresLab          bool    `json:"requires_lab"`
	RoomType             string  `json:"room_type"`
	DepartmentID         *int64  `json:"department_id"`
	TrackID              *int64  `json:"track_id"`
	GradeLevelIDs        []int64 `json:"grade_level_ids"`
}

// Rules validates the subject body.
func (f *SubjectForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.ShortName, rule.Max(30)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Type, rule.Required, rule.In(subjectTypes...)),
		rule.Field(&f.WeeklyPeriods, rule.Required, rule.Min(1), rule.Max(40)),
		rule.Field(&f.RoomType, rule.Max(40)),
	)
}

// Subjects renders the subject table with grade scopes.
func Subjects(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params subjectIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	grades, err := model.Query[academicsmodels.GradeLevel]().WhereEq("school_id", school.ID).OrderBy("sequence").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	gradeNames := make(map[int64]string, len(grades))
	for _, grade := range grades {
		gradeNames[grade.ID] = grade.Name
	}

	tracks, err := model.Query[academicsmodels.Track]().WhereEq("school_id", school.ID).OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	departments, err := model.Query[academicsmodels.Department]().WhereEq("school_id", school.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[academicsmodels.Subject]().WhereEq("school_id", school.ID)
	if params.GradeLevelID != 0 {
		scopes, err := model.Query[academicsmodels.SubjectGrade]().WhereEq("grade_level_id", params.GradeLevelID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		ids := make([]int64, 0, len(scopes))
		for _, scope := range scopes {
			ids = append(ids, scope.SubjectID)
		}
		query = query.WhereIn("id", ids)
	}
	if params.Type != "" {
		query = query.WhereEq("type", params.Type)
	}
	if search := strings.TrimSpace(params.Search); search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(name ILIKE ? OR code ILIKE ?)", like, like)
	}

	subjectRows, err := query.With("grades", "department").OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	subjects := make([]inertia.Props, 0, len(subjectRows))
	for _, subject := range subjectRows {
		scopes := make([]inertia.Props, 0, len(subject.Grades))
		for _, scope := range subject.Grades {
			if name, ok := gradeNames[scope.GradeLevelID]; ok {
				scopes = append(scopes, inertia.Props{"id": scope.GradeLevelID, "name": name})
			}
		}
		department := ""
		if subject.Department != nil {
			department = subject.Department.Name
		}
		item := inertia.Props{
			"id":                   subject.ID,
			"code":                 subject.Code,
			"name":                 subject.Name,
			"type":                 subject.Type,
			"weeklyPeriods":        subject.WeeklyPeriods,
			"requiresDoublePeriod": subject.RequiresDoublePeriod,
			"requiresLab":          subject.RequiresLab,
			"department":           department,
			"grades":               scopes,
		}
		if subject.ShortName != nil {
			item["shortName"] = *subject.ShortName
		}
		if subject.RoomType != nil {
			item["roomType"] = *subject.RoomType
		}
		subjects = append(subjects, item)
	}

	typeCounts := make(map[string]int, len(subjectTypes))
	for _, subjectType := range subjectTypes {
		count, err := model.Query[academicsmodels.Subject]().WhereEq("school_id", school.ID).WhereEq("type", subjectType).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		typeCounts[subjectType] = count
	}

	return inertia.Render("School/Admin/Academics/Subjects/Index", inertia.Props{
		"subjects":    subjects,
		"grades":      grades,
		"tracks":      tracks,
		"departments": departments,
		"typeOptions": subjectTypes,
		"filters":     inertia.Props{"gradeLevelId": params.GradeLevelID, "type": params.Type, "search": params.Search},
		"stats":       inertia.Props{"total": len(subjects), "byType": typeCounts},
	})
}

// StoreSubject creates a subject with its grade scopes.
func StoreSubject(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	form, err := r.Validate[SubjectForm]()
	if err != nil {
		return web.Fail(err)
	}

	gradeIDs := uniqueInt64(form.GradeLevelIDs)
	if len(gradeIDs) == 0 {
		return fieldError("grade_level_ids", "Pilih minimal satu jenjang.")
	}
	grades := make([]academics.SubjectGradeInput, 0, len(gradeIDs))
	for _, gradeID := range gradeIDs {
		if _, err := model.Query[academicsmodels.GradeLevel]().WhereEq("id", gradeID).WhereEq("school_id", school.ID).First(r); err != nil {
			if db.IsNotFound(err) {
				return fieldError("grade_level_ids", "Jenjang tidak ditemukan.")
			}

			return web.Fail(err)
		}
		grades = append(grades, academics.SubjectGradeInput{GradeLevelID: gradeID, TrackID: form.TrackID})
	}
	if form.TrackID != nil {
		if _, err := model.Query[academicsmodels.Track]().WhereEq("id", *form.TrackID).WhereEq("school_id", school.ID).First(r); err != nil {
			if db.IsNotFound(err) {
				return fieldError("track_id", "Track tidak ditemukan.")
			}

			return web.Fail(err)
		}
	}
	if form.DepartmentID != nil {
		if _, err := model.Query[academicsmodels.Department]().WhereEq("id", *form.DepartmentID).WhereEq("school_id", school.ID).First(r); err != nil {
			if db.IsNotFound(err) {
				return fieldError("department_id", "Departemen tidak ditemukan.")
			}

			return web.Fail(err)
		}
	}

	subject, err := academics.CreateSubject(r, academics.SubjectInput{
		Code:                 form.Code,
		Name:                 form.Name,
		ShortName:            form.ShortName,
		Description:          form.Description,
		DepartmentID:         form.DepartmentID,
		Type:                 academicsmodels.SubjectType(form.Type),
		WeeklyPeriods:        form.WeeklyPeriods,
		RequiresDoublePeriod: form.RequiresDoublePeriod,
		RequiresLab:          form.RequiresLab,
		RoomType:             form.RoomType,
		Grades:               grades,
	})
	if err != nil {
		var webErr *web.Error
		if errors.As(err, &webErr) && webErr.Status == http.StatusUnprocessableEntity {
			return fieldError("code", "Kode mapel sudah dipakai atau data tidak valid.")
		}

		return web.Fail(err)
	}

	return web.RedirectRoute("school.subjects.index").With("status", "Mapel "+subject.Name+" berhasil dibuat.")
}

func uniqueInt64(values []int64) []int64 {
	seen := make(map[int64]bool, len(values))
	unique := make([]int64, 0, len(values))
	for _, value := range values {
		if value == 0 || seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}

	return unique
}
