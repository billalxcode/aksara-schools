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
	"app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionAlumniView guards reading alumni.
	PermissionAlumniView = "people.alumni.view"
	// PermissionAlumniManage guards changing alumni.
	PermissionAlumniManage = "people.alumni.manage"
)

// AlumniInput describes an alumni profile.
type AlumniInput struct {
	StudentID        *int64
	Name             string
	NISN             string
	Email            string
	Phone            string
	GraduationYearID *int64
	GraduatedOn      *date.Date
}

// CreateAlumnus stores a graduate for the school in ctx, optionally from a
// graduated student.
func CreateAlumnus(ctx context.Context, in AlumniInput) (*models.Alumnus, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	var student *models.Student
	if in.StudentID != nil {
		student, err = studentRow(ctx, schoolID, *in.StudentID)
		if err != nil {
			return nil, err
		}
		if student.Status != models.StudentStatusGraduated {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa belum berstatus lulus.")
		}
	}

	name := strings.TrimSpace(in.Name)
	if name == "" && student != nil {
		name = student.Name
	}
	if name == "" || len(name) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama wajib diisi maksimal 150 karakter.")
	}

	nisn := strings.TrimSpace(in.NISN)
	if nisn == "" && student != nil && student.NISN != nil {
		nisn = *student.NISN
	}
	var nisnPtr *string
	if nisn != "" {
		if len(nisn) > 30 || !studentDigitsPattern.MatchString(nisn) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "NISN harus angka maksimal 30 digit.")
		}
		nisnPtr = &nisn
	}

	email, err := alumniEmail(in.Email)
	if err != nil {
		return nil, err
	}
	phone, err := alumniPhone(in.Phone)
	if err != nil {
		return nil, err
	}

	if in.GraduationYearID != nil {
		if _, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", *in.GraduationYearID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Tahun kelulusan tidak ditemukan.")
			}

			return nil, err
		}
	}

	var graduatedOn *date.Date
	if in.GraduatedOn != nil {
		if in.GraduatedOn.After(date.Of(date.Now(ctx))) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal lulus tidak boleh di masa depan.")
		}
		value := *in.GraduatedOn
		graduatedOn = &value
	}

	row := &models.Alumnus{
		SchoolID:         schoolID,
		StudentID:        in.StudentID,
		GraduationYearID: in.GraduationYearID,
		Name:             name,
		NISN:             nisnPtr,
		Email:            email,
		Phone:            phone,
		GraduatedOn:      graduatedOn,
		Status:           models.AlumniActive,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah memiliki profil alumni.")
		}

		return nil, err
	}

	return row, nil
}

// Alumni lists the school's alumni, optionally for one graduation year, by
// name.
func Alumni(ctx context.Context, graduationYearID int64) ([]models.Alumnus, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Alumnus]().WhereEq("school_id", schoolID)
	if graduationYearID != 0 {
		if _, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", graduationYearID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Tahun kelulusan tidak ditemukan.")
			}

			return nil, err
		}
		query = query.WhereEq("graduation_year_id", graduationYearID)
	}

	return query.OrderBy("name").OrderBy("id").Get(ctx)
}

// Alumnus returns one alumni profile of the school in ctx.
func Alumnus(ctx context.Context, id int64) (*models.Alumnus, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.Alumnus]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Alumni tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

// UpdateAlumniContact changes the stored email and phone.
func UpdateAlumniContact(ctx context.Context, id int64, email, phone string) (*models.Alumnus, error) {
	row, err := Alumnus(ctx, id)
	if err != nil {
		return nil, err
	}

	validatedEmail, err := alumniEmail(email)
	if err != nil {
		return nil, err
	}
	validatedPhone, err := alumniPhone(phone)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, row, db.Values{"email": validatedEmail, "phone": validatedPhone}); err != nil {
		return nil, err
	}

	return row, nil
}

// ArchiveAlumnus retires a profile without deleting it.
func ArchiveAlumnus(ctx context.Context, id int64) (*models.Alumnus, error) {
	row, err := Alumnus(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status == models.AlumniArchived {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Alumni sudah diarsipkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.AlumniArchived}); err != nil {
		return nil, err
	}

	return row, nil
}

func alumniEmail(value string) (*string, error) {
	email := strings.ToLower(strings.TrimSpace(value))
	if email == "" {
		return nil, nil
	}
	if len(email) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Email maksimal 150 karakter.")
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Email tidak valid.")
	}

	return &email, nil
}

func alumniPhone(value string) (*string, error) {
	phone := strings.TrimSpace(value)
	if phone == "" {
		return nil, nil
	}
	if len(phone) > 30 || !guardianContactPattern.MatchString(phone) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Telepon tidak valid.")
	}

	return &phone, nil
}
