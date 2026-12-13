package academics

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/academics/models"
	"app/modules/platform"
)

// PermissionClassesManage guards changes to a school's classes.
const PermissionClassesManage = "academics.classes.manage"

// ClassInput describes one class section.
type ClassInput struct {
	AcademicYearID int64
	GradeLevelID   int64
	TrackID        *int64
	Section        string
	Code           string
	DisplayName    string
	Capacity       int
}

// CreateClass stores a class section for the school in ctx.
func CreateClass(ctx context.Context, in ClassInput) (*models.Class, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	year, err := academicYearRow(ctx, schoolID, in.AcademicYearID)
	if err != nil {
		return nil, err
	}

	grade, err := model.Query[models.GradeLevel]().WhereEq("id", in.GradeLevelID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Grade level tidak ditemukan.")
		}

		return nil, err
	}

	var track *models.Track
	if in.TrackID != nil {
		row, err := model.Query[models.Track]().WhereEq("id", *in.TrackID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Track tidak ditemukan.")
			}

			return nil, err
		}
		track = &row
	}

	section := strings.TrimSpace(in.Section)
	if len(section) > 10 || !subjectCodePattern.MatchString(section) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Section tidak valid.")
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !subjectCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode kelas tidak valid.")
	}

	if in.Capacity < 1 || in.Capacity > 200 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kapasitas harus 1 sampai 200.")
	}

	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		displayName = grade.Code + section
		if track != nil {
			displayName = grade.Code + "-" + track.Code + "-" + section
		}
	}
	if len(displayName) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama tampilan maksimal 100 karakter.")
	}

	row := &models.Class{
		SchoolID:       schoolID,
		AcademicYearID: year.ID,
		GradeLevelID:   grade.ID,
		TrackID:        in.TrackID,
		Section:        section,
		Code:           code,
		DisplayName:    displayName,
		Capacity:       in.Capacity,
		Status:         models.StructureStatusActive,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kelas sudah ada pada tahun ini.")
		}

		return nil, err
	}

	return row, nil
}

// Classes lists the school's classes, optionally for one academic year.
func Classes(ctx context.Context, academicYearID int64) ([]models.Class, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Class]().WhereEq("school_id", schoolID)
	if academicYearID != 0 {
		year, err := academicYearRow(ctx, schoolID, academicYearID)
		if err != nil {
			return nil, err
		}
		query = query.WhereEq("academic_year_id", year.ID)
	}

	return query.OrderByDesc("academic_year_id").OrderBy("display_name").Get(ctx)
}
