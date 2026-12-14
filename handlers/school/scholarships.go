package school

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/finance"
	financemodels "app/modules/finance/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

var scholarshipTypes = []string{"scholarship", "discount", "waiver"}
var scholarshipStatuses = []string{"active", "ended", "revoked"}

type scholarshipIndexQuery struct {
	ProgramID int64  `json:"program_id"`
	Status    string `json:"status"`
	Page      int    `json:"page"`
}

// ScholarshipProgramForm is the create body for a program.
type ScholarshipProgramForm struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	ValueType string `json:"value_type"`
	Value     string `json:"value"`
}

// Rules validates the program body.
func (f *ScholarshipProgramForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In(scholarshipTypes...)),
		rule.Field(&f.ValueType, rule.Required, rule.In("percentage", "amount")),
		rule.Field(&f.Value, rule.Required),
	)
}

// ScholarshipAwardForm is the create body for an award.
type ScholarshipAwardForm struct {
	ProgramID      int64  `json:"program_id"`
	StudentID      int64  `json:"student_id"`
	AcademicYearID *int64 `json:"academic_year_id"`
	AwardedOn      string `json:"awarded_on"`
	Note           string `json:"note"`
}

// Rules validates the award body.
func (f *ScholarshipAwardForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.Max(255)),
	)
}

// EndAwardForm closes an award.
type EndAwardForm struct {
	EndedOn string `json:"ended_on"`
	Status  string `json:"status"`
}

// Rules validates the closing body.
func (f *EndAwardForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("ended", "revoked")),
	)
}

// Scholarships renders programs and awards.
func Scholarships(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params scholarshipIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	programRows, err := model.Query[financemodels.ScholarshipProgram]().WhereEq("school_id", school.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	programs := make([]inertia.Props, 0, len(programRows))
	for _, program := range programRows {
		active, err := model.Query[financemodels.ScholarshipAward]().
			WhereEq("program_id", program.ID).
			WhereEq("status", financemodels.AwardStatusActive).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		total, err := model.Query[financemodels.ScholarshipAward]().WhereEq("program_id", program.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}

		item := inertia.Props{
			"id": program.ID, "code": program.Code, "name": program.Name, "type": program.Type,
			"activeAwards": active, "totalAwards": total,
		}
		if program.Percentage != nil {
			item["percentage"] = program.Percentage.String()
		}
		if program.Amount != nil {
			item["amount"] = program.Amount.String()
		}
		programs = append(programs, item)
	}

	query := model.Query[financemodels.ScholarshipAward]().WhereEq("school_id", school.ID)
	if params.ProgramID != 0 {
		query = query.WhereEq("program_id", params.ProgramID)
	}
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	awardRows, err := query.With("program", "student", "academic_year").OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	awards := make([]inertia.Props, 0, len(awardRows))
	for _, award := range awardRows {
		item := inertia.Props{
			"id":        award.ID,
			"awardedOn": award.AwardedOn.String(),
			"status":    award.Status,
		}
		if award.Program != nil {
			item["program"] = award.Program.Name
		}
		if award.Student != nil {
			item["student"] = award.Student.Name
		}
		if award.AcademicYear != nil {
			item["year"] = award.AcademicYear.Label
		}
		if award.EndedOn != nil {
			item["endedOn"] = award.EndedOn.String()
		}
		if award.Note != nil {
			item["note"] = *award.Note
		}
		awards = append(awards, item)
	}

	activeAwards, err := model.Query[financemodels.ScholarshipAward]().WhereEq("school_id", school.ID).WhereEq("status", financemodels.AwardStatusActive).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	endedAwards, err := model.Query[financemodels.ScholarshipAward]().WhereEq("school_id", school.ID).Where("status", "!=", financemodels.AwardStatusActive).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	studentsReceiving, err := model.Query[financemodels.ScholarshipAward]().WhereEq("school_id", school.ID).WhereEq("status", financemodels.AwardStatusActive).CountDistinct(r, "student_id")
	if err != nil {
		return web.Fail(err)
	}

	students, err := model.Query[peoplemodels.Student]().
		WhereEq("school_id", school.ID).
		WhereEq("status", peoplemodels.StudentStatusActive).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	studentOptions := make([]inertia.Props, 0, len(students))
	for _, student := range students {
		studentOptions = append(studentOptions, inertia.Props{"id": student.ID, "name": student.Name, "nis": student.NIS})
	}

	years, err := model.Query[academicsmodels.AcademicYear]().WhereEq("school_id", school.ID).OrderByDesc("starts_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("School/Admin/Finance/Scholarships/Index", inertia.Props{
		"programs": programs,
		"awards":   awards,
		"students": studentOptions,
		"years":    years,
		"types":    scholarshipTypes,
		"statuses": scholarshipStatuses,
		"filters":  inertia.Props{"programId": params.ProgramID, "status": params.Status},
		"pagination": inertia.Props{
			"page": page, "perPage": perPage, "total": total, "lastPage": lastPage,
		},
		"stats": inertia.Props{
			"programs": len(programs), "activeAwards": activeAwards, "endedAwards": endedAwards, "students": studentsReceiving,
		},
	})
}

// StoreScholarshipProgram creates a program.
func StoreScholarshipProgram(r *web.Request) *web.Response {
	form, err := r.Validate[ScholarshipProgramForm]()
	if err != nil {
		return web.Fail(err)
	}

	value, err := numeric.Parse(strings.TrimSpace(form.Value))
	if err != nil {
		return fieldError("value", "Nilai harus angka.")
	}

	input := finance.ScholarshipProgramInput{
		Code: form.Code,
		Name: form.Name,
		Type: financemodels.ScholarshipType(form.Type),
	}
	if form.ValueType == "percentage" {
		input.Percentage = &value
	} else {
		input.Amount = &value
	}

	if _, err := finance.CreateScholarshipProgram(r, input); err != nil {
		if isUnprocessable(err) {
			return fieldError("value", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Program beasiswa dibuat.")
}

// StoreScholarshipAward gives a program to a student.
func StoreScholarshipAward(r *web.Request) *web.Response {
	form, err := r.Validate[ScholarshipAwardForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ProgramID == 0 {
		return fieldError("program_id", "Program wajib dipilih.")
	}
	if form.StudentID == 0 {
		return fieldError("student_id", "Siswa wajib dipilih.")
	}

	awardedOn, failure := parseOptionalDate(r, "awarded_on", form.AwardedOn)
	if failure != nil {
		return failure
	}

	if _, err := finance.AwardScholarship(r, finance.AwardInput{
		ProgramID:      form.ProgramID,
		StudentID:      form.StudentID,
		AcademicYearID: form.AcademicYearID,
		AwardedOn:      awardedOn,
		Note:           form.Note,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("student_id", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Beasiswa diberikan.")
}

// EndScholarshipAward ends or revokes an award.
func EndScholarshipAward(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("award"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[EndAwardForm]()
	if err != nil {
		return web.Fail(err)
	}

	endedOn, failure := parseOptionalDate(r, "ended_on", form.EndedOn)
	if failure != nil {
		return failure
	}

	if _, err := finance.EndScholarship(r, id, endedOn, financemodels.AwardStatus(form.Status)); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Beasiswa ditutup.")
}
