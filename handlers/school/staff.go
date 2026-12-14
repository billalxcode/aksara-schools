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

	academicsmodels "app/modules/academics/models"
	"app/modules/people"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

type staffIndexQuery struct {
	Search       string `json:"search"`
	Status       string `json:"status"`
	DepartmentID int64  `json:"department_id"`
	Page         int    `json:"page"`
}

// StaffForm is the create and edit body for staff.
type StaffForm struct {
	Name           string `json:"name"`
	EmployeeNumber string `json:"employee_number"`
	Gender         string `json:"gender"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	Position       string `json:"position"`
	DepartmentID   *int64 `json:"department_id"`
	EmploymentType string `json:"employment_type"`
}

// Rules validates the staff body.
func (f *StaffForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.EmployeeNumber, rule.Required, rule.Max(30)),
		rule.Field(&f.Gender, rule.Required, rule.In("male", "female")),
		rule.Field(&f.Email, rule.Email, rule.Max(150)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Position, rule.Required, rule.Max(100)),
		rule.Field(&f.EmploymentType, rule.Required, rule.In(employmentTypes...)),
	)
}

// StaffList renders the paginated staff table.
func StaffList(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params staffIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[peoplemodels.Staff]().WhereEq("school_id", school.ID)
	if search := strings.TrimSpace(params.Search); search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(name ILIKE ? OR employee_number ILIKE ?)", like, like)
	}
	if params.Status != "" {
		query = query.WhereEq("employment_status", params.Status)
	}
	if params.DepartmentID != 0 {
		query = query.WhereEq("department_id", params.DepartmentID)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	staff, err := query.OrderBy("name").OrderBy("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	active, err := model.Query[peoplemodels.Staff]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusActive).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	onLeave, err := model.Query[peoplemodels.Staff]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusOnLeave).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	archived, err := model.Query[peoplemodels.Staff]().WhereEq("school_id", school.ID).WhereEq("employment_status", peoplemodels.EmploymentStatusArchived).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	departments, err := model.Query[academicsmodels.Department]().WhereEq("school_id", school.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	departmentOptions := make([]inertia.Props, 0, len(departments))
	for _, department := range departments {
		departmentOptions = append(departmentOptions, inertia.Props{"id": department.ID, "name": department.Name})
	}

	return inertia.Render("School/Admin/People/Staff/Index", inertia.Props{
		"staff":           staff,
		"departments":     departmentOptions,
		"employmentTypes": employmentTypes,
		"filters":         inertia.Props{"search": params.Search, "status": params.Status, "departmentId": params.DepartmentID},
		"pagination":      inertia.Props{"page": page, "perPage": perPage, "total": total, "lastPage": lastPage},
		"stats":           inertia.Props{"active": active, "onLeave": onLeave, "archived": archived},
	})
}

// StoreStaff creates a staff member in the current school.
func StoreStaff(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	form, err := r.Validate[StaffForm]()
	if err != nil {
		return web.Fail(err)
	}
	if failure := validateStaff(r, school.ID, form, 0); failure != nil {
		return failure
	}

	if _, err := people.CreateStaff(r, staffInput(form)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("school.staff.index").With("status", "Staff berhasil ditambahkan.")
}

// UpdateStaff changes a staff member's profile.
func UpdateStaff(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	member, failure := staffFromRoute(r, school.ID)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[StaffForm]()
	if err != nil {
		return web.Fail(err)
	}
	if failure := validateStaff(r, school.ID, form, member.ID); failure != nil {
		return failure
	}

	if _, err := people.UpdateStaff(r, member.ID, staffInput(form)); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Data staff diperbarui.")
}

// ArchiveStaff retires a staff member without deleting the record.
func ArchiveStaff(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	member, failure := staffFromRoute(r, school.ID)
	if failure != nil {
		return failure
	}
	if member.EmploymentStatus == peoplemodels.EmploymentStatusArchived {
		return web.Back().With("error", "Staff sudah diarsipkan.")
	}

	if _, err := people.ArchiveStaff(r, member.ID); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Staff diarsipkan.")
}

func staffFromRoute(r *web.Request, schoolID int64) (*peoplemodels.Staff, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("staff"), 10, 64)
	if err != nil {
		return nil, web.Abort(http.StatusNotFound)
	}

	member, err := model.Query[peoplemodels.Staff]().WhereEq("id", id).WhereEq("school_id", schoolID).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Abort(http.StatusNotFound)
		}

		return nil, web.Fail(err)
	}

	return &member, nil
}

func validateStaff(r *web.Request, schoolID int64, form StaffForm, exceptID int64) *web.Response {
	query := model.Query[peoplemodels.Staff]().WhereEq("school_id", schoolID).WhereEq("employee_number", strings.TrimSpace(form.EmployeeNumber))
	if exceptID != 0 {
		query = query.Where("id", "!=", exceptID)
	}
	taken, err := query.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return fieldError("employee_number", "NIP sudah dipakai di sekolah ini.")
	}

	if form.DepartmentID != nil {
		if _, err := model.Query[academicsmodels.Department]().WhereEq("id", *form.DepartmentID).WhereEq("school_id", schoolID).First(r); err != nil {
			if db.IsNotFound(err) {
				return fieldError("department_id", "Departemen tidak ditemukan.")
			}

			return web.Fail(err)
		}
	}

	return nil
}

func staffInput(form StaffForm) people.StaffInput {
	return people.StaffInput{
		EmployeeNumber: strings.TrimSpace(form.EmployeeNumber),
		Name:           strings.TrimSpace(form.Name),
		Gender:         peoplemodels.Gender(form.Gender),
		Email:          form.Email,
		Phone:          form.Phone,
		Position:       strings.TrimSpace(form.Position),
		DepartmentID:   form.DepartmentID,
		EmploymentType: peoplemodels.EmploymentType(form.EmploymentType),
	}
}
