package people

import (
	"context"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	documentsmodels "app/modules/documents/models"
	identitymodels "app/modules/identity/models"
	"app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionTeachersView guards reading teacher records.
	PermissionTeachersView = "people.teachers.view"
	// PermissionTeachersManage guards changing teacher records.
	PermissionTeachersManage = "people.teachers.manage"
)

var teacherPhonePattern = regexp.MustCompile(`^[0-9 +()-]+$`)

// TeacherInput holds the editable teacher profile.
type TeacherInput struct {
	EmployeeNumber string
	NUPTK          string
	Name           string
	Gender         models.Gender
	DateOfBirth    *date.Date
	Email          string
	Phone          string
	EmploymentType models.EmploymentType
	UserID         *int64
	PhotoFileID    *int64
	JoinedOn       *date.Date
}

// TeacherFilter narrows a teacher list.
type TeacherFilter struct {
	EmploymentType   models.EmploymentType
	EmploymentStatus models.EmploymentStatus
}

// CreateTeacher stores an active teacher for the school in ctx.
func CreateTeacher(ctx context.Context, in TeacherInput) (*models.Teacher, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	teacher, err := validateTeacher(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}
	teacher.SchoolID = schoolID
	teacher.EmploymentStatus = models.EmploymentStatusActive

	if err := model.Create(ctx, &teacher); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "NIP atau NUPTK sudah dipakai.")
		}

		return nil, err
	}

	return &teacher, nil
}

// UpdateTeacher changes a teacher of the school in ctx. Status and archive
// state change through their own functions.
func UpdateTeacher(ctx context.Context, id int64, in TeacherInput) (*models.Teacher, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	teacher, err := teacherRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}

	validated, err := validateTeacher(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, teacher, db.Values{
		"user_id":         validated.UserID,
		"photo_file_id":   validated.PhotoFileID,
		"employee_number": validated.EmployeeNumber,
		"nuptk":           validated.NUPTK,
		"name":            validated.Name,
		"gender":          validated.Gender,
		"date_of_birth":   validated.DateOfBirth,
		"email":           validated.Email,
		"phone":           validated.Phone,
		"employment_type": validated.EmploymentType,
		"joined_on":       validated.JoinedOn,
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "NIP atau NUPTK sudah dipakai.")
		}

		return nil, err
	}

	return teacher, nil
}

// Teachers lists the school's teachers, optionally filtered, by name.
func Teachers(ctx context.Context, filter TeacherFilter) ([]models.Teacher, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Teacher]().WhereEq("school_id", schoolID)
	if filter.EmploymentType != "" {
		query = query.WhereEq("employment_type", filter.EmploymentType)
	}
	if filter.EmploymentStatus != "" {
		query = query.WhereEq("employment_status", filter.EmploymentStatus)
	}

	return query.OrderBy("name").OrderBy("id").Get(ctx)
}

// Teacher returns one teacher of the school in ctx.
func Teacher(ctx context.Context, id int64) (*models.Teacher, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return teacherRow(ctx, schoolID, id)
}

// SetTeacherStatus changes a teacher's employment status. Archiving has its
// own function.
func SetTeacherStatus(ctx context.Context, id int64, status models.EmploymentStatus) (*models.Teacher, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	if !status.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status guru tidak valid.")
	}
	if status == models.EmploymentStatusArchived {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Gunakan fungsi arsip untuk mengarsipkan guru.")
	}

	teacher, err := teacherRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, teacher, db.Values{"employment_status": status}); err != nil {
		return nil, err
	}

	return teacher, nil
}

// ArchiveTeacher retires a teacher without deleting the record.
func ArchiveTeacher(ctx context.Context, id int64) (*models.Teacher, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	teacher, err := teacherRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}
	if teacher.ArchivedAt != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Guru sudah diarsipkan.")
	}

	if err := model.Update(ctx, teacher, db.Values{
		"employment_status": models.EmploymentStatusArchived,
		"archived_at":       date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return teacher, nil
}

func validateTeacher(ctx context.Context, schoolID int64, in TeacherInput) (models.Teacher, error) {
	var teacher models.Teacher

	employeeNumber := strings.TrimSpace(in.EmployeeNumber)
	if employeeNumber == "" || len(employeeNumber) > 30 || !studentIdentifierPattern.MatchString(employeeNumber) {
		return teacher, web.Errorf(http.StatusUnprocessableEntity, "NIP tidak valid.")
	}
	teacher.EmployeeNumber = employeeNumber

	if nuptk := strings.TrimSpace(in.NUPTK); nuptk != "" {
		if len(nuptk) > 30 || !studentIdentifierPattern.MatchString(nuptk) {
			return teacher, web.Errorf(http.StatusUnprocessableEntity, "NUPTK tidak valid.")
		}
		teacher.NUPTK = &nuptk
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 150 {
		return teacher, web.Errorf(http.StatusUnprocessableEntity, "Nama guru wajib diisi maksimal 150 karakter.")
	}
	teacher.Name = name

	if !in.Gender.Valid() {
		return teacher, web.Errorf(http.StatusUnprocessableEntity, "Jenis kelamin tidak valid.")
	}
	teacher.Gender = in.Gender

	if in.DateOfBirth != nil {
		if in.DateOfBirth.After(date.Of(date.Now(ctx))) {
			return teacher, web.Errorf(http.StatusUnprocessableEntity, "Tanggal lahir tidak boleh di masa depan.")
		}
		teacher.DateOfBirth = in.DateOfBirth
	}

	if email := strings.ToLower(strings.TrimSpace(in.Email)); email != "" {
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email || len(email) > 150 {
			return teacher, web.Errorf(http.StatusUnprocessableEntity, "Email guru tidak valid.")
		}
		teacher.Email = &email
	}

	if phone := strings.TrimSpace(in.Phone); phone != "" {
		if len(phone) > 30 || !teacherPhonePattern.MatchString(phone) {
			return teacher, web.Errorf(http.StatusUnprocessableEntity, "Telepon guru tidak valid.")
		}
		teacher.Phone = &phone
	}

	employmentType := in.EmploymentType
	if employmentType == "" {
		employmentType = models.EmploymentPermanent
	}
	if !employmentType.Valid() {
		return teacher, web.Errorf(http.StatusUnprocessableEntity, "Tipe kepegawaian tidak valid.")
	}
	teacher.EmploymentType = employmentType

	if in.UserID != nil {
		active, err := model.Query[identitymodels.SchoolMembership]().
			WhereEq("school_id", schoolID).
			WhereEq("user_id", *in.UserID).
			WhereEq("status", identitymodels.MembershipStatusActive).
			Exists(ctx)
		if err != nil {
			return teacher, err
		}
		if !active {
			return teacher, web.Errorf(http.StatusNotFound, "User guru tidak ditemukan.")
		}
		teacher.UserID = in.UserID
	}

	if in.PhotoFileID != nil {
		if _, err := model.Query[documentsmodels.File]().
			WhereEq("id", *in.PhotoFileID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return teacher, web.Errorf(http.StatusNotFound, "Foto tidak ditemukan.")
			}

			return teacher, err
		}
		teacher.PhotoFileID = in.PhotoFileID
	}

	if in.JoinedOn != nil {
		joined := *in.JoinedOn
		teacher.JoinedOn = &joined
	}

	return teacher, nil
}

func teacherRow(ctx context.Context, schoolID, id int64) (*models.Teacher, error) {
	teacher, err := model.Query[models.Teacher]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Guru tidak ditemukan.")
		}

		return nil, err
	}

	return &teacher, nil
}
