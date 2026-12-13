package academics

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/academics/models"
	"app/modules/platform"
)

// PermissionAcademicYearsManage guards changes to academic years and terms.
const PermissionAcademicYearsManage = "academics.academic_year.manage"

var academicYearLabelPattern = regexp.MustCompile(`^(\d{4})/(\d{4})$`)

// AcademicYearInput describes one school year.
type AcademicYearInput struct {
	Label    string
	StartsOn date.Date
	EndsOn   date.Date
}

// TermInput describes one semester.
type TermInput struct {
	Name     string
	Sequence int
	StartsOn date.Date
	EndsOn   date.Date
}

// CreateAcademicYear stores a school year for the school in ctx.
func CreateAcademicYear(ctx context.Context, in AcademicYearInput) (*models.AcademicYear, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	label, err := validateYearLabel(in.Label)
	if err != nil {
		return nil, err
	}
	if in.StartsOn.IsZero() || in.EndsOn.IsZero() || !in.StartsOn.Before(in.EndsOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal mulai harus sebelum tanggal selesai.")
	}

	row := &models.AcademicYear{
		SchoolID: schoolID,
		Label:    label,
		StartsOn: in.StartsOn,
		EndsOn:   in.EndsOn,
		Status:   models.AcademicYearStatusDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Label tahun ajaran sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// AcademicYears lists the school's years, newest first.
func AcademicYears(ctx context.Context) ([]models.AcademicYear, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.AcademicYear]().
		WhereEq("school_id", schoolID).
		OrderByDesc("starts_on").
		OrderByDesc("id").
		Get(ctx)
}

// SetAcademicYearStatus changes one year's status. Only one year per school may
// be active.
func SetAcademicYearStatus(ctx context.Context, id int64, status models.AcademicYearStatus) (*models.AcademicYear, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	if !status.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status tahun ajaran tidak valid.")
	}

	row, err := model.Query[models.AcademicYear]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return nil, err
	}

	if err := model.Update(ctx, &row, db.Values{"status": status}); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Sudah ada tahun ajaran aktif.")
		}

		return nil, err
	}

	return &row, nil
}

// CreateTerm stores a semester inside a year of the school in ctx.
func CreateTerm(ctx context.Context, academicYearID int64, in TermInput) (*models.Term, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	year, err := model.Query[models.AcademicYear]().
		WhereEq("id", academicYearID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama semester wajib diisi maksimal 50 karakter.")
	}
	if in.Sequence < 1 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Urutan semester minimal 1.")
	}
	if in.StartsOn.IsZero() || in.EndsOn.IsZero() || !in.StartsOn.Before(in.EndsOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal semester tidak valid.")
	}
	if in.StartsOn.Before(year.StartsOn) || in.EndsOn.After(year.EndsOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Semester harus berada di dalam tahun ajaran.")
	}

	row := &models.Term{
		SchoolID:       schoolID,
		AcademicYearID: year.ID,
		Name:           name,
		Sequence:       in.Sequence,
		StartsOn:       in.StartsOn,
		EndsOn:         in.EndsOn,
		Status:         models.AcademicYearStatusDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Urutan semester sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Terms lists a year's semesters in order.
func Terms(ctx context.Context, academicYearID int64) ([]models.Term, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	year, err := model.Query[models.AcademicYear]().WhereEq("id", academicYearID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.Term]().WhereEq("academic_year_id", year.ID).OrderBy("sequence").Get(ctx)
}

func validateYearLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if len(label) > 20 {
		return "", web.Errorf(http.StatusUnprocessableEntity, "Label tahun ajaran tidak valid.")
	}

	matches := academicYearLabelPattern.FindStringSubmatch(label)
	if matches == nil {
		return "", web.Errorf(http.StatusUnprocessableEntity, "Label tahun ajaran harus berformat 2026/2027.")
	}

	first, err := strconv.Atoi(matches[1])
	if err != nil {
		return "", web.Errorf(http.StatusUnprocessableEntity, "Label tahun ajaran tidak valid.")
	}
	second, err := strconv.Atoi(matches[2])
	if err != nil || second != first+1 {
		return "", web.Errorf(http.StatusUnprocessableEntity, "Tahun kedua harus satu tahun setelah tahun pertama.")
	}

	return label, nil
}
