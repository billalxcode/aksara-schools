package finance

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/finance/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

const (
	// PermissionScholarshipsView guards reading scholarship data.
	PermissionScholarshipsView = "finance.scholarships.view"
	// PermissionScholarshipsManage guards changing scholarship data.
	PermissionScholarshipsManage = "finance.scholarships.manage"
)

// ScholarshipProgramInput describes a scholarship or discount program.
type ScholarshipProgramInput struct {
	Code       string
	Name       string
	Type       models.ScholarshipType
	Percentage *numeric.Decimal
	Amount     *numeric.Decimal
}

// AwardInput describes a program award to a student.
type AwardInput struct {
	ProgramID      int64
	StudentID      int64
	AcademicYearID *int64
	AwardedOn      date.Date
	Note           string
}

// CreateScholarshipProgram stores a program for the school in ctx. Exactly
// one of percentage and amount is required.
func CreateScholarshipProgram(ctx context.Context, in ScholarshipProgramInput) (*models.ScholarshipProgram, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !financeKeyPattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode program tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama program wajib diisi maksimal 100 karakter.")
	}

	programType := in.Type
	if programType == "" {
		programType = models.ScholarshipTypeScholarship
	}
	if !programType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe program tidak valid.")
	}

	if (in.Percentage == nil) == (in.Amount == nil) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi tepat satu dari persentase atau nominal.")
	}
	if in.Percentage != nil && (in.Percentage.Sign() <= 0 || in.Percentage.Cmp(numeric.FromInt(100)) > 0) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Persentase harus lebih dari 0 dan maksimal 100.")
	}
	if in.Amount != nil && (in.Amount.Sign() <= 0 || in.Amount.Cmp(numeric.MustParse(maxMoney)) > 0) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nominal tidak valid.")
	}

	row := &models.ScholarshipProgram{
		SchoolID:   schoolID,
		Code:       code,
		Name:       name,
		Type:       programType,
		Percentage: in.Percentage,
		Amount:     in.Amount,
		IsActive:   true,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode program sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// ScholarshipPrograms lists the school's programs.
func ScholarshipPrograms(ctx context.Context) ([]models.ScholarshipProgram, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.ScholarshipProgram]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// AwardScholarship gives a program to a student. Only one award per program
// and student may be active.
func AwardScholarship(ctx context.Context, in AwardInput) (*models.ScholarshipAward, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	program, err := model.Query[models.ScholarshipProgram]().WhereEq("id", in.ProgramID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Program tidak ditemukan.")
		}

		return nil, err
	}
	if !program.IsActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Program tidak aktif.")
	}

	if _, err := model.Query[peoplemodels.Student]().WhereEq("id", in.StudentID).WhereEq("school_id", schoolID).First(ctx); err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	if in.AcademicYearID != nil {
		if _, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", *in.AcademicYearID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
			}

			return nil, err
		}
	}

	awarded := in.AwardedOn
	if awarded.IsZero() {
		awarded = date.Of(date.Now(ctx))
	}
	if awarded.After(date.Of(date.Now(ctx))) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal pemberian tidak boleh di masa depan.")
	}

	note := strings.TrimSpace(in.Note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	active, err := model.Query[models.ScholarshipAward]().
		WhereEq("program_id", program.ID).
		WhereEq("student_id", in.StudentID).
		WhereNull("ended_on").
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Beasiswa aktif untuk siswa ini sudah ada.")
	}

	row := &models.ScholarshipAward{
		SchoolID:       schoolID,
		ProgramID:      program.ID,
		StudentID:      in.StudentID,
		AcademicYearID: in.AcademicYearID,
		AwardedOn:      awarded,
		Status:         models.AwardStatusActive,
		Note:           notePtr,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Beasiswa aktif untuk siswa ini sudah ada.")
		}

		return nil, err
	}

	return row, nil
}

// EndScholarship ends or revokes an active award.
func EndScholarship(ctx context.Context, awardID int64, endedOn date.Date, status models.AwardStatus) (*models.ScholarshipAward, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.ScholarshipAward]().WhereEq("id", awardID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Pemberian beasiswa tidak ditemukan.")
		}

		return nil, err
	}
	if row.Status != models.AwardStatusActive || row.EndedOn != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pemberian beasiswa sudah tidak aktif.")
	}
	if !status.Valid() || status == models.AwardStatusActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Status akhir tidak valid.")
	}

	ended := endedOn
	if ended.IsZero() {
		ended = date.Of(date.Now(ctx))
	}
	if ended.Before(row.AwardedOn) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal akhir tidak valid.")
	}

	if err := model.Update(ctx, &row, db.Values{"ended_on": ended, "status": status}); err != nil {
		return nil, err
	}

	return &row, nil
}

// StudentScholarships lists a student's awards, newest first.
func StudentScholarships(ctx context.Context, studentID int64) ([]models.ScholarshipAward, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	student, err := model.Query[peoplemodels.Student]().WhereEq("id", studentID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Siswa tidak ditemukan.")
		}

		return nil, err
	}

	return model.Query[models.ScholarshipAward]().WhereEq("student_id", student.ID).OrderByDesc("id").Get(ctx)
}
