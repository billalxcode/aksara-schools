package school

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

var employmentTypes = []string{"permanent", "temporary", "contract", "honorary", "intern", "retired", "part_time", "volunteer"}

type teacherIndexQuery struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Page   int    `json:"page"`
}

// TeacherForm is the create and edit body for teachers.
type TeacherForm struct {
	Name           string `json:"name"`
	EmployeeNumber string `json:"employee_number"`
	NUPTK          string `json:"nuptk"`
	Gender         string `json:"gender"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	EmploymentType string `json:"employment_type"`
}

// Rules validates the teacher body.
func (f *TeacherForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.EmployeeNumber, rule.Required, rule.Max(30)),
		rule.Field(&f.NUPTK, rule.Max(30)),
		rule.Field(&f.Gender, rule.Required, rule.In("male", "female")),
		rule.Field(&f.Email, rule.Email, rule.Max(150)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.EmploymentType, rule.Required, rule.In(employmentTypes...)),
	)
}

// Teachers renders the paginated teacher table.
func Teachers(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params teacherIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[peoplemodels.Teacher]().WhereEq("school_id", school.ID)
	if search := strings.TrimSpace(params.Search); search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(name ILIKE ? OR employee_number ILIKE ?)", like, like)
	}
	if params.Status != "" {
		query = query.WhereEq("employment_status", params.Status)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	teachers, err := query.OrderBy("name").OrderBy("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	active, err := model.Query[peoplemodels.Teacher]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusActive).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	onLeave, err := model.Query[peoplemodels.Teacher]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusOnLeave).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	archived, err := model.Query[peoplemodels.Teacher]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusArchived).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("School/Admin/People/Teachers/Index", inertia.Props{
		"teachers":        teachers,
		"employmentTypes": employmentTypes,
		"filters":         inertia.Props{"search": params.Search, "status": params.Status},
		"pagination":      inertia.Props{"page": page, "perPage": perPage, "total": total, "lastPage": lastPage},
		"stats":           inertia.Props{"active": active, "onLeave": onLeave, "archived": archived},
	})
}

// StoreTeacher creates a teacher in the current school.
func StoreTeacher(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	form, err := r.Validate[TeacherForm]()
	if err != nil {
		return web.Fail(err)
	}
	if failure := validateTeacher(r, school.ID, form, 0); failure != nil {
		return failure
	}

	if _, err := people.CreateTeacher(r, teacherInput(form)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("school.teachers.index").With("status", "Guru berhasil ditambahkan.")
}

// UpdateTeacher changes a teacher's profile.
func UpdateTeacher(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	teacher, failure := teacherFromRoute(r, school.ID)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[TeacherForm]()
	if err != nil {
		return web.Fail(err)
	}
	if failure := validateTeacher(r, school.ID, form, teacher.ID); failure != nil {
		return failure
	}

	if _, err := people.UpdateTeacher(r, teacher.ID, teacherInput(form)); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Data guru diperbarui.")
}

// ArchiveTeacher retires a teacher without deleting the record.
func ArchiveTeacher(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	teacher, failure := teacherFromRoute(r, school.ID)
	if failure != nil {
		return failure
	}
	if teacher.EmploymentStatus == peoplemodels.EmploymentStatusArchived {
		return web.Back().With("error", "Guru sudah diarsipkan.")
	}

	if _, err := people.ArchiveTeacher(r, teacher.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Guru diarsipkan.")
}

func teacherFromRoute(r *web.Request, schoolID int64) (*peoplemodels.Teacher, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("teacher"), 10, 64)
	if err != nil {
		return nil, web.Abort(http.StatusNotFound)
	}

	teacher, err := model.Query[peoplemodels.Teacher]().WhereEq("id", id).WhereEq("school_id", schoolID).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Abort(http.StatusNotFound)
		}

		return nil, web.Fail(err)
	}

	return &teacher, nil
}

func validateTeacher(r *web.Request, schoolID int64, form TeacherForm, exceptID int64) *web.Response {
	numberQuery := model.Query[peoplemodels.Teacher]().WhereEq("school_id", schoolID).WhereEq("employee_number", strings.TrimSpace(form.EmployeeNumber))
	if exceptID != 0 {
		numberQuery = numberQuery.Where("id", "!=", exceptID)
	}
	taken, err := numberQuery.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return fieldError("employee_number", "NIP sudah dipakai di sekolah ini.")
	}

	if nuptk := strings.TrimSpace(form.NUPTK); nuptk != "" {
		nuptkQuery := model.Query[peoplemodels.Teacher]().WhereEq("school_id", schoolID).WhereEq("nuptk", nuptk)
		if exceptID != 0 {
			nuptkQuery = nuptkQuery.Where("id", "!=", exceptID)
		}
		taken, err := nuptkQuery.Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return fieldError("nuptk", "NUPTK sudah dipakai di sekolah ini.")
		}
	}

	return nil
}

func teacherInput(form TeacherForm) people.TeacherInput {
	return people.TeacherInput{
		EmployeeNumber: strings.TrimSpace(form.EmployeeNumber),
		NUPTK:          strings.TrimSpace(form.NUPTK),
		Name:           strings.TrimSpace(form.Name),
		Gender:         peoplemodels.Gender(form.Gender),
		Email:          form.Email,
		Phone:          form.Phone,
		EmploymentType: peoplemodels.EmploymentType(form.EmploymentType),
	}
}
