package people

import (
	"context"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	identitymodels "app/modules/identity/models"
	"app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionGuardiansView guards reading guardian records.
	PermissionGuardiansView = "people.guardians.view"
	// PermissionGuardiansManage guards changing guardian records.
	PermissionGuardiansManage = "people.guardians.manage"
)

var guardianContactPattern = regexp.MustCompile(`^[0-9 +()-]+$`)

// GuardianInput holds the editable guardian profile.
type GuardianInput struct {
	Name         string
	Relationship models.GuardianRelationship
	Email        string
	Phone        string
	UserID       *int64
}

// GuardianLinkInput holds the contact roles of one student-guardian link.
type GuardianLinkInput struct {
	IsPrimary       bool
	IsEmergency     bool
	ReceivesBilling bool
	CanPickup       bool
}

// CreateGuardian stores a guardian for the school in ctx.
func CreateGuardian(ctx context.Context, in GuardianInput) (*models.Guardian, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	guardian, err := validateGuardian(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}
	guardian.SchoolID = schoolID

	if err := model.Create(ctx, &guardian); err != nil {
		return nil, err
	}

	return &guardian, nil
}

// UpdateGuardian changes a guardian of the school in ctx.
func UpdateGuardian(ctx context.Context, id int64, in GuardianInput) (*models.Guardian, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	guardian, err := guardianRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}

	validated, err := validateGuardian(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, guardian, db.Values{
		"user_id":      validated.UserID,
		"name":         validated.Name,
		"relationship": validated.Relationship,
		"email":        validated.Email,
		"phone":        validated.Phone,
	}); err != nil {
		return nil, err
	}

	return guardian, nil
}

// Guardians lists the school's guardians by name.
func Guardians(ctx context.Context) ([]models.Guardian, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Guardian]().WhereEq("school_id", schoolID).OrderBy("name").Get(ctx)
}

// LinkGuardian connects a guardian to a student with contact roles.
func LinkGuardian(ctx context.Context, studentID, guardianID int64, in GuardianLinkInput) (*models.StudentGuardian, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, studentID)
	if err != nil {
		return nil, err
	}
	guardian, err := guardianRow(ctx, schoolID, guardianID)
	if err != nil {
		return nil, err
	}

	linked, err := model.Query[models.StudentGuardian]().
		WhereEq("student_id", student.ID).
		WhereEq("guardian_id", guardian.ID).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if linked {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Wali sudah terhubung dengan siswa.")
	}

	if in.IsPrimary {
		primary, err := model.Query[models.StudentGuardian]().
			WhereEq("student_id", student.ID).
			WhereEq("is_primary", true).
			Exists(ctx)
		if err != nil {
			return nil, err
		}
		if primary {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah memiliki wali utama.")
		}
	}

	row := &models.StudentGuardian{
		SchoolID:        schoolID,
		StudentID:       student.ID,
		GuardianID:      guardian.ID,
		IsPrimary:       in.IsPrimary,
		IsEmergency:     in.IsEmergency,
		ReceivesBilling: in.ReceivesBilling,
		CanPickup:       in.CanPickup,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Relasi wali sudah ada.")
		}

		return nil, err
	}

	return row, nil
}

// UnlinkGuardian removes one student-guardian link.
func UnlinkGuardian(ctx context.Context, studentID, guardianID int64) error {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return err
	}

	row, err := model.Query[models.StudentGuardian]().
		WhereEq("school_id", schoolID).
		WhereEq("student_id", studentID).
		WhereEq("guardian_id", guardianID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusNotFound, "Relasi wali tidak ditemukan.")
		}

		return err
	}

	return model.Delete(ctx, &row)
}

// GuardiansOf lists a student's guardian links, primary first, with each
// guardian loaded.
func GuardiansOf(ctx context.Context, studentID int64) ([]models.StudentGuardian, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, studentID)
	if err != nil {
		return nil, err
	}

	return model.Query[models.StudentGuardian]().
		WhereEq("student_id", student.ID).
		With("guardian").
		OrderByDesc("is_primary").
		OrderBy("id").
		Get(ctx)
}

func validateGuardian(ctx context.Context, schoolID int64, in GuardianInput) (models.Guardian, error) {
	var guardian models.Guardian

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 150 {
		return guardian, web.Errorf(http.StatusUnprocessableEntity, "Nama wali wajib diisi maksimal 150 karakter.")
	}
	guardian.Name = name

	relationship := in.Relationship
	if relationship == "" {
		relationship = models.GuardianGuardian
	}
	if !relationship.Valid() {
		return guardian, web.Errorf(http.StatusUnprocessableEntity, "Hubungan wali tidak valid.")
	}
	guardian.Relationship = relationship

	if email := strings.ToLower(strings.TrimSpace(in.Email)); email != "" {
		address, err := mail.ParseAddress(email)
		if err != nil || address.Address != email || len(email) > 150 {
			return guardian, web.Errorf(http.StatusUnprocessableEntity, "Email wali tidak valid.")
		}
		guardian.Email = &email
	}

	if phone := strings.TrimSpace(in.Phone); phone != "" {
		if len(phone) > 30 || !guardianContactPattern.MatchString(phone) {
			return guardian, web.Errorf(http.StatusUnprocessableEntity, "Telepon wali tidak valid.")
		}
		guardian.Phone = &phone
	}

	if in.UserID != nil {
		active, err := model.Query[identitymodels.SchoolMembership]().
			WhereEq("school_id", schoolID).
			WhereEq("user_id", *in.UserID).
			WhereEq("status", identitymodels.MembershipStatusActive).
			Exists(ctx)
		if err != nil {
			return guardian, err
		}
		if !active {
			return guardian, web.Errorf(http.StatusNotFound, "User wali tidak ditemukan.")
		}
		guardian.UserID = in.UserID
	}

	return guardian, nil
}

func guardianRow(ctx context.Context, schoolID, id int64) (*models.Guardian, error) {
	row, err := model.Query[models.Guardian]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Wali tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
