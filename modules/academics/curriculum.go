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

// PermissionCurriculumManage guards changes to a school's curriculum.
const PermissionCurriculumManage = "academics.curriculum.manage"

// CurriculumInput describes a curriculum version.
type CurriculumInput struct {
	AcademicYearID int64
	Name           string
	Type           models.CurriculumType
}

// CreateCurriculum stores a draft curriculum for one academic year.
func CreateCurriculum(ctx context.Context, in CurriculumInput) (*models.Curriculum, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	year, err := academicYearRow(ctx, schoolID, in.AcademicYearID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama kurikulum wajib diisi maksimal 100 karakter.")
	}

	curriculumType := in.Type
	if curriculumType == "" {
		curriculumType = models.CurriculumTypeMerdeka
	}
	if !curriculumType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe kurikulum tidak valid.")
	}

	row := &models.Curriculum{
		SchoolID:       schoolID,
		AcademicYearID: year.ID,
		Name:           name,
		Type:           curriculumType,
		Status:         models.CurriculumStatusDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama kurikulum sudah dipakai pada tahun ini.")
		}

		return nil, err
	}

	return row, nil
}

// Curricula lists the school's curriculum versions, optionally for one year.
func Curricula(ctx context.Context, academicYearID int64) ([]models.Curriculum, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.Curriculum]().WhereEq("school_id", schoolID)
	if academicYearID != 0 {
		year, err := academicYearRow(ctx, schoolID, academicYearID)
		if err != nil {
			return nil, err
		}
		query = query.WhereEq("academic_year_id", year.ID)
	}

	return query.OrderByDesc("academic_year_id").OrderBy("name").Get(ctx)
}

// PublishCurriculum moves a draft to published.
func PublishCurriculum(ctx context.Context, id int64) (*models.Curriculum, error) {
	row, err := curriculumRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.CurriculumStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kurikulum tidak dapat diterbitkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.CurriculumStatusPublished}); err != nil {
		return nil, err
	}

	return row, nil
}

// ArchiveCurriculum retires a draft or published curriculum.
func ArchiveCurriculum(ctx context.Context, id int64) (*models.Curriculum, error) {
	row, err := curriculumRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status == models.CurriculumStatusArchived {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kurikulum sudah diarsipkan.")
	}

	if err := model.Update(ctx, row, db.Values{"status": models.CurriculumStatusArchived}); err != nil {
		return nil, err
	}

	return row, nil
}

// CopyCurriculumToYear starts a new draft in another year of the same school,
// linked to its source.
func CopyCurriculumToYear(ctx context.Context, id int64, academicYearID int64) (*models.Curriculum, error) {
	source, err := curriculumRow(ctx, id)
	if err != nil {
		return nil, err
	}

	target, err := academicYearRow(ctx, source.SchoolID, academicYearID)
	if err != nil {
		return nil, err
	}

	row := &models.Curriculum{
		SchoolID:         source.SchoolID,
		AcademicYearID:   target.ID,
		Name:             source.Name,
		Type:             source.Type,
		SourceTemplateID: &source.ID,
		Status:           models.CurriculumStatusDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama kurikulum sudah dipakai pada tahun tujuan.")
		}

		return nil, err
	}

	return row, nil
}

func academicYearRow(ctx context.Context, schoolID, yearID int64) (models.AcademicYear, error) {
	year, err := model.Query[models.AcademicYear]().WhereEq("id", yearID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return year, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return year, err
	}

	return year, nil
}

func curriculumRow(ctx context.Context, id int64) (*models.Curriculum, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.Curriculum]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Kurikulum tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
