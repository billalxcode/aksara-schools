package people

import (
	"context"
	"net/http"
	"net/mail"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	documentsmodels "app/modules/documents/models"
	identitymodels "app/modules/identity/models"
	"app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionStaffView guards reading staff records.
	PermissionStaffView = "people.staff.view"
	// PermissionStaffManage guards changing staff records.
	PermissionStaffManage = "people.staff.manage"
)

// StaffInput holds the editable staff profile.
type StaffInput struct {
	EmployeeNumber string
	Name           string
	Gender         models.Gender
	DateOfBirth    *date.Date
	Email          string
	Phone          string
	Position       string
	EmploymentType models.EmploymentType
	UserID         *int64
	PhotoFileID    *int64
	DepartmentID   *int64
	JoinedOn       *date.Date
}

// StaffFilter narrows a staff list.
type StaffFilter struct {
	EmploymentType   models.EmploymentType
	EmploymentStatus models.EmploymentStatus
	DepartmentID     *int64
}

// CreateStaff stores an active staff member for the school in ctx.
func CreateStaff(ctx context.Context, in StaffInput) (*models.Staff, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	member, err := validateStaff(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}
	member.SchoolID = schoolID
	member.EmploymentStatus = models.EmploymentStatusActive

	if err := model.Create(ctx, &member); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "NIP staff sudah dipakai.")
		}

		return nil, err
	}

	return &member, nil
}

// UpdateStaff changes a staff member of the school in ctx.
func UpdateStaff(ctx context.Context, id int64, in StaffInput) (*models.Staff, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	member, err := staffRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}

	validated, err := validateStaff(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, member, db.Values{
		"user_id":         validated.UserID,
		"photo_file_id":   validated.PhotoFileID,
		"department_id":   validated.DepartmentID,
		"employee_number": validated.EmployeeNumber,
		"name":            validated.Name,
		"gender":          validated.Gender,
		"date_of_birth":   validated.DateOfBirth,
		"email":           validated.Email,
		"phone":           validated.Phone,
		"position":        validated.Position,
		"employment_type": validated.EmploymentType,
		"joined_on":       validated.JoinedOn,
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "NIP staff sudah dipakai.")
		}

		return nil, err
	}

	return member, nil
}

// Staff lists the school's staff, optionally filtered, by name.
func Staff(ctx context.Context, filter StaffFilter) ([]models.Staff, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Staff]().WhereEq("school_id", schoolID)
	if filter.EmploymentType != "" {
		query = query.WhereEq("employment_type", filter.EmploymentType)
	}
	if filter.EmploymentStatus != "" {
		query = query.WhereEq("employment_status", filter.EmploymentStatus)
	}
	if filter.DepartmentID != nil {
		query = query.WhereEq("department_id", *filter.DepartmentID)
	}

	return query.OrderBy("name").OrderBy("id").Get(ctx)
}

// StaffMember returns one staff member of the school in ctx.
func StaffMember(ctx context.Context, id int64) (*models.Staff, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return staffRow(ctx, schoolID, id)
}

// SetStaffStatus changes a staff member's employment status. Archiving has its
// own function.
func SetStaffStatus(ctx context.Context, id int64, status models.EmploymentStatus) (*models.Staff, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	if !status.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status staff tidak valid.")
	}
	if status == models.EmploymentStatusArchived {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Gunakan fungsi arsip untuk mengarsipkan staff.")
	}

	member, err := staffRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, member, db.Values{"employment_status": status}); err != nil {
		return nil, err
	}

	return member, nil
}

// ArchiveStaff retires a staff member without deleting the record.
func ArchiveStaff(ctx context.Context, id int64) (*models.Staff, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	member, err := staffRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}
	if member.ArchivedAt != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Staff sudah diarsipkan.")
	}

	if err := model.Update(ctx, member, db.Values{
		"employment_status": models.EmploymentStatusArchived,
		"archived_at":       date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return member, nil
}

func validateStaff(ctx context.Context, schoolID int64, in StaffInput) (models.Staff, error) {
	var member models.Staff

	employeeNumber := strings.TrimSpace(in.EmployeeNumber)
	if employeeNumber == "" || len(employeeNumber) > 30 || !studentIdentifierPattern.MatchString(employeeNumber) {
		return member, web.Errorf(http.StatusUnprocessableEntity, "NIP staff tidak valid.")
	}
	member.EmployeeNumber = employeeNumber

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 150 {
		return member, web.Errorf(http.StatusUnprocessableEntity, "Nama staff wajib diisi maksimal 150 karakter.")
	}
	member.Name = name

	if !in.Gender.Valid() {
		return member, web.Errorf(http.StatusUnprocessableEntity, "Jenis kelamin tidak valid.")
	}
	member.Gender = in.Gender

	if in.DateOfBirth != nil {
		if in.DateOfBirth.After(date.Of(date.Now(ctx))) {
			return member, web.Errorf(http.StatusUnprocessableEntity, "Tanggal lahir tidak boleh di masa depan.")
		}
		member.DateOfBirth = in.DateOfBirth
	}

	if email := strings.ToLower(strings.TrimSpace(in.Email)); email != "" {
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email || len(email) > 150 {
			return member, web.Errorf(http.StatusUnprocessableEntity, "Email staff tidak valid.")
		}
		member.Email = &email
	}

	if phone := strings.TrimSpace(in.Phone); phone != "" {
		if len(phone) > 30 || !teacherPhonePattern.MatchString(phone) {
			return member, web.Errorf(http.StatusUnprocessableEntity, "Telepon staff tidak valid.")
		}
		member.Phone = &phone
	}

	position := strings.TrimSpace(in.Position)
	if position == "" || len(position) > 100 {
		return member, web.Errorf(http.StatusUnprocessableEntity, "Posisi wajib diisi maksimal 100 karakter.")
	}
	member.Position = position

	employmentType := in.EmploymentType
	if employmentType == "" {
		employmentType = models.EmploymentPermanent
	}
	if !employmentType.Valid() {
		return member, web.Errorf(http.StatusUnprocessableEntity, "Tipe kepegawaian tidak valid.")
	}
	member.EmploymentType = employmentType

	if in.UserID != nil {
		active, err := model.Query[identitymodels.SchoolMembership]().
			WhereEq("school_id", schoolID).
			WhereEq("user_id", *in.UserID).
			WhereEq("status", identitymodels.MembershipStatusActive).
			Exists(ctx)
		if err != nil {
			return member, err
		}
		if !active {
			return member, web.Errorf(http.StatusNotFound, "User staff tidak ditemukan.")
		}
		member.UserID = in.UserID
	}

	if in.PhotoFileID != nil {
		if _, err := model.Query[documentsmodels.File]().
			WhereEq("id", *in.PhotoFileID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return member, web.Errorf(http.StatusNotFound, "Foto tidak ditemukan.")
			}

			return member, err
		}
		member.PhotoFileID = in.PhotoFileID
	}

	if in.DepartmentID != nil {
		if _, err := model.Query[academicsmodels.Department]().
			WhereEq("id", *in.DepartmentID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return member, web.Errorf(http.StatusNotFound, "Departemen tidak ditemukan.")
			}

			return member, err
		}
		member.DepartmentID = in.DepartmentID
	}

	if in.JoinedOn != nil {
		joined := *in.JoinedOn
		member.JoinedOn = &joined
	}

	return member, nil
}

func staffRow(ctx context.Context, schoolID, id int64) (*models.Staff, error) {
	member, err := model.Query[models.Staff]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Staff tidak ditemukan.")
		}

		return nil, err
	}

	return &member, nil
}
