package people

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	documentsmodels "app/modules/documents/models"
	"app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionStudentsView guards reading student records.
	PermissionStudentsView = "people.students.view"
	// PermissionStudentsManage guards changing student records.
	PermissionStudentsManage = "people.students.manage"
)

var (
	studentIdentifierPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	studentDigitsPattern     = regexp.MustCompile(`^[0-9]+$`)
)

// StudentInput holds the editable core profile.
type StudentInput struct {
	NIS           string
	NISN          string
	Name          string
	PreferredName string
	Gender        models.Gender
	DateOfBirth   date.Date
	ClassID       *int64
	PhotoFileID   *int64
	AdmissionDate *date.Date
}

// StudentFilter narrows a student list.
type StudentFilter struct {
	ClassID *int64
	Status  models.StudentStatus
}

// CreateStudent stores an active student for the school in ctx.
func CreateStudent(ctx context.Context, in StudentInput) (*models.Student, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := validateStudent(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}
	student.SchoolID = schoolID
	student.Status = models.StudentStatusActive

	if err := model.Create(ctx, &student); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "NIS atau NISN sudah dipakai.")
		}

		return nil, err
	}

	return &student, nil
}

// UpdateStudent changes a student of the school in ctx. Status and archive
// state are changed through their own functions.
func UpdateStudent(ctx context.Context, id int64, in StudentInput) (*models.Student, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}

	validated, err := validateStudent(ctx, schoolID, in)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, student, db.Values{
		"nis":            validated.NIS,
		"nisn":           validated.NISN,
		"name":           validated.Name,
		"preferred_name": validated.PreferredName,
		"gender":         validated.Gender,
		"date_of_birth":  validated.DateOfBirth,
		"class_id":       validated.ClassID,
		"photo_file_id":  validated.PhotoFileID,
		"admission_date": validated.AdmissionDate,
	}); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "NIS atau NISN sudah dipakai.")
		}

		return nil, err
	}

	return student, nil
}

// Students lists the school's students, optionally filtered, by name.
func Students(ctx context.Context, filter StudentFilter) ([]models.Student, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Student]().WhereEq("school_id", schoolID)
	if filter.ClassID != nil {
		query = query.WhereEq("class_id", *filter.ClassID)
	}
	if filter.Status != "" {
		query = query.WhereEq("status", filter.Status)
	}

	return query.OrderBy("name").OrderBy("id").Get(ctx)
}

// Student returns one student of the school in ctx.
func Student(ctx context.Context, id int64) (*models.Student, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return studentRow(ctx, schoolID, id)
}

// SetStudentStatus changes a student's lifecycle status. Archiving has its own
// function.
func SetStudentStatus(ctx context.Context, id int64, status models.StudentStatus) (*models.Student, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	if !status.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status siswa tidak valid.")
	}
	if status == models.StudentStatusArchived {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Gunakan fungsi arsip untuk mengarsipkan siswa.")
	}

	student, err := studentRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, student, db.Values{"status": status}); err != nil {
		return nil, err
	}

	return student, nil
}

// ArchiveStudent retires a student without deleting the record.
func ArchiveStudent(ctx context.Context, id int64) (*models.Student, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := studentRow(ctx, schoolID, id)
	if err != nil {
		return nil, err
	}
	if student.ArchivedAt != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah diarsipkan.")
	}

	if err := model.Update(ctx, student, db.Values{
		"status":      models.StudentStatusArchived,
		"archived_at": date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return student, nil
}

func validateStudent(ctx context.Context, schoolID int64, in StudentInput) (models.Student, error) {
	var student models.Student

	nis := strings.TrimSpace(in.NIS)
	if len(nis) > 30 || !studentIdentifierPattern.MatchString(nis) {
		return student, web.Errorf(http.StatusUnprocessableEntity, "NIS tidak valid.")
	}
	student.NIS = nis

	if nisn := strings.TrimSpace(in.NISN); nisn != "" {
		if len(nisn) > 30 || !studentDigitsPattern.MatchString(nisn) {
			return student, web.Errorf(http.StatusUnprocessableEntity, "NISN harus angka maksimal 30 digit.")
		}
		student.NISN = &nisn
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 150 {
		return student, web.Errorf(http.StatusUnprocessableEntity, "Nama wajib diisi maksimal 150 karakter.")
	}
	student.Name = name

	if preferred := strings.TrimSpace(in.PreferredName); preferred != "" {
		if len(preferred) > 100 {
			return student, web.Errorf(http.StatusUnprocessableEntity, "Nama panggilan maksimal 100 karakter.")
		}
		student.PreferredName = &preferred
	}

	if !in.Gender.Valid() {
		return student, web.Errorf(http.StatusUnprocessableEntity, "Jenis kelamin tidak valid.")
	}
	student.Gender = in.Gender

	if in.DateOfBirth.IsZero() {
		return student, web.Errorf(http.StatusUnprocessableEntity, "Tanggal lahir wajib diisi.")
	}
	if in.DateOfBirth.After(date.Of(date.Now(ctx))) {
		return student, web.Errorf(http.StatusUnprocessableEntity, "Tanggal lahir tidak boleh di masa depan.")
	}
	student.DateOfBirth = in.DateOfBirth

	if in.ClassID != nil {
		if _, err := model.Query[academicsmodels.Class]().
			WhereEq("id", *in.ClassID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return student, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
			}

			return student, err
		}
		student.ClassID = in.ClassID
	}

	if in.PhotoFileID != nil {
		if _, err := model.Query[documentsmodels.File]().
			WhereEq("id", *in.PhotoFileID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return student, web.Errorf(http.StatusNotFound, "Foto tidak ditemukan.")
			}

			return student, err
		}
		student.PhotoFileID = in.PhotoFileID
	}

	if in.AdmissionDate != nil {
		admission := *in.AdmissionDate
		student.AdmissionDate = &admission
	}

	return student, nil
}

func studentRow(ctx context.Context, schoolID, id int64) (*models.Student, error) {
	student, err := model.Query[models.Student]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	return &student, nil
}
