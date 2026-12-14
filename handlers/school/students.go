package school

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

type studentIndexQuery struct {
	Search  string `json:"search"`
	Status  string `json:"status"`
	ClassID int64  `json:"class_id"`
	Page    int    `json:"page"`
}

// StudentForm is the create and edit body.
type StudentForm struct {
	Name        string `json:"name"`
	NIS         string `json:"nis"`
	NISN        string `json:"nisn"`
	Gender      string `json:"gender"`
	DateOfBirth string `json:"date_of_birth"`
	ClassID     *int64 `json:"class_id"`
}

// Rules validates the student body.
func (f *StudentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.NIS, rule.Required, rule.Max(30)),
		rule.Field(&f.NISN, rule.Max(30)),
		rule.Field(&f.Gender, rule.Required, rule.In("male", "female")),
		rule.Field(&f.DateOfBirth, rule.Required, rule.DateFormat("2006-01-02")),
	)
}

// Students renders the searchable, paginated student table.
func Students(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params studentIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[peoplemodels.Student]().WhereEq("school_id", school.ID)
	if search := strings.TrimSpace(params.Search); search != "" {
		like := "%" + search + "%"
		query = query.WhereRaw("(name ILIKE ? OR nis ILIKE ?)", like, like)
	}
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}
	if params.ClassID != 0 {
		query = query.WhereEq("class_id", params.ClassID)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	students, err := query.With("class").
		OrderBy("name").
		OrderBy("id").
		Limit(perPage).
		Offset((page - 1) * perPage).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	active, err := model.Query[peoplemodels.Student]().WhereEq("school_id", school.ID).WhereEq("status", peoplemodels.StudentStatusActive).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	archived, err := model.Query[peoplemodels.Student]().WhereEq("school_id", school.ID).WhereEq("status", peoplemodels.StudentStatusArchived).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	newThisMonth, err := model.Query[peoplemodels.Student]().WhereEq("school_id", school.ID).Where("created_at", ">=", monthStart).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	classRows, err := model.Query[academicsmodels.Class]().WhereEq("school_id", school.ID).OrderBy("display_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	classes := make([]inertia.Props, 0, len(classRows))
	distribution := make([]inertia.Props, 0, len(classRows))
	for _, class := range classRows {
		classes = append(classes, inertia.Props{"id": class.ID, "name": class.DisplayName})

		count, err := model.Query[peoplemodels.Student]().
			WhereEq("class_id", class.ID).
			WhereEq("status", peoplemodels.StudentStatusActive).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		distribution = append(distribution, inertia.Props{
			"id": class.ID, "name": class.DisplayName, "students": count, "capacity": class.Capacity,
		})
	}

	return inertia.Render("School/Admin/Students/Index", inertia.Props{
		"students":     students,
		"classes":      classes,
		"filters":      inertia.Props{"search": params.Search, "status": params.Status, "classId": params.ClassID},
		"pagination":   inertia.Props{"page": page, "perPage": perPage, "total": total, "lastPage": lastPage},
		"stats":        inertia.Props{"active": active, "archived": archived, "newThisMonth": newThisMonth},
		"distribution": distribution,
	})
}

// StoreStudent creates a student in the current school.
func StoreStudent(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	form, err := r.Validate[StudentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if failure := validateStudent(r, school.ID, form, 0); failure != nil {
		return failure
	}

	dateOfBirth, _ := date.Parse(form.DateOfBirth)
	student := &peoplemodels.Student{
		SchoolID:    school.ID,
		ClassID:     form.ClassID,
		NIS:         strings.TrimSpace(form.NIS),
		NISN:        optionalStudentText(form.NISN),
		Name:        strings.TrimSpace(form.Name),
		Gender:      peoplemodels.Gender(form.Gender),
		DateOfBirth: dateOfBirth,
		Status:      peoplemodels.StudentStatusActive,
	}
	if err := model.Create(r, student); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("school.students.show", "student", student.ID).With("status", "Siswa berhasil ditambahkan.")
}

// ShowStudent renders one student with guardians and enrollment history.
func ShowStudent(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	student, failure := studentFromRoute(r, school.ID)
	if failure != nil {
		return failure
	}

	guardians, err := model.Query[peoplemodels.StudentGuardian]().
		WhereEq("student_id", student.ID).
		With("guardian").
		OrderByDesc("is_primary").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	enrollments, err := model.Query[peoplemodels.Enrollment]().
		WhereEq("student_id", student.ID).
		With("class").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	classes, err := model.Query[academicsmodels.Class]().WhereEq("school_id", school.ID).OrderBy("display_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	classOptions := make([]inertia.Props, 0, len(classes))
	for _, class := range classes {
		classOptions = append(classOptions, inertia.Props{"id": class.ID, "name": class.DisplayName})
	}

	return inertia.Render("School/Admin/Students/Show", inertia.Props{
		"student":     student,
		"guardians":   guardians,
		"enrollments": enrollments,
		"classes":     classOptions,
	})
}

// UpdateStudent changes a student's profile fields.
func UpdateStudent(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	student, failure := studentFromRoute(r, school.ID)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[StudentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if failure := validateStudent(r, school.ID, form, student.ID); failure != nil {
		return failure
	}

	dateOfBirth, _ := date.Parse(form.DateOfBirth)
	if err := model.Update(r, student, db.Values{
		"name":          strings.TrimSpace(form.Name),
		"nis":           strings.TrimSpace(form.NIS),
		"nisn":          optionalStudentText(form.NISN),
		"gender":        form.Gender,
		"date_of_birth": dateOfBirth,
		"class_id":      form.ClassID,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Data siswa diperbarui.")
}

// ArchiveStudent retires a student without deleting the record.
func ArchiveStudent(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	student, failure := studentFromRoute(r, school.ID)
	if failure != nil {
		return failure
	}
	if student.Status == peoplemodels.StudentStatusArchived {
		return web.Back().With("error", "Siswa sudah diarsipkan.")
	}

	if err := model.Update(r, student, db.Values{
		"status":      peoplemodels.StudentStatusArchived,
		"archived_at": date.Now(r).UTC(),
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Siswa diarsipkan.")
}

func studentFromRoute(r *web.Request, schoolID int64) (*peoplemodels.Student, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("student"), 10, 64)
	if err != nil {
		return nil, web.Abort(http.StatusNotFound)
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", id).WhereEq("school_id", schoolID).With("class").First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Abort(http.StatusNotFound)
		}

		return nil, web.Fail(err)
	}

	return &student, nil
}

func validateStudent(r *web.Request, schoolID int64, form StudentForm, exceptID int64) *web.Response {
	query := model.Query[peoplemodels.Student]().WhereEq("school_id", schoolID).WhereEq("nis", strings.TrimSpace(form.NIS))
	if exceptID != 0 {
		query = query.Where("id", "!=", exceptID)
	}
	taken, err := query.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return studentFieldError("nis", "NIS sudah dipakai di sekolah ini.")
	}

	if form.ClassID != nil {
		if _, err := model.Query[academicsmodels.Class]().WhereEq("id", *form.ClassID).WhereEq("school_id", schoolID).First(r); err != nil {
			if db.IsNotFound(err) {
				return studentFieldError("class_id", "Kelas tidak ditemukan.")
			}

			return web.Fail(err)
		}
	}

	if _, err := date.Parse(form.DateOfBirth); err != nil {
		return studentFieldError("date_of_birth", "Tanggal lahir tidak valid.")
	}

	return nil
}

func studentFieldError(field, message string) *web.Response {
	errs := validation.Errors{}
	errs.Add(field, message)

	return web.Fail(&web.InputError{Fields: errs})
}

func optionalStudentText(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
