package academics

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/academics/models"
	"app/modules/platform"
	platformmodels "app/modules/platform/models"
)

// PermissionStructureManage guards changes to a school's academic structure.
const PermissionStructureManage = "academics.structure.manage"

var structureCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// GradeLevelInput describes one grade.
type GradeLevelInput struct {
	Code     string
	Name     string
	Sequence int
}

// TrackInput describes one track.
type TrackInput struct {
	Code  string
	Name  string
	Level models.TrackLevel
	Type  models.TrackType
}

// DepartmentInput describes one department.
type DepartmentInput struct {
	Name     string
	ParentID *int64
}

// SeedGradeLevels creates the default grades of the school's type and returns
// every grade. Existing codes are kept.
func SeedGradeLevels(ctx context.Context) ([]models.GradeLevel, error) {
	school, err := platform.RequireSchool(ctx)
	if err != nil {
		return nil, err
	}

	var grades []int
	switch school.SchoolType {
	case platformmodels.SchoolTypeSD:
		grades = []int{1, 2, 3, 4, 5, 6}
	case platformmodels.SchoolTypeSMP:
		grades = []int{7, 8, 9}
	case platformmodels.SchoolTypeSMA, platformmodels.SchoolTypeSMK:
		grades = []int{10, 11, 12}
	default:
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jenis sekolah tidak dikenal.")
	}

	seeded := make([]models.GradeLevel, 0, len(grades))
	for _, grade := range grades {
		code := strconv.Itoa(grade)

		existing, err := model.Query[models.GradeLevel]().
			WhereEq("school_id", school.ID).
			WhereEq("code", code).
			First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return nil, err
		}
		if err == nil {
			seeded = append(seeded, existing)

			continue
		}

		row := &models.GradeLevel{
			SchoolID: school.ID,
			Code:     code,
			Name:     fmt.Sprintf("Kelas %d", grade),
			Sequence: grade,
			Status:   models.StructureStatusActive,
		}
		if err := model.Create(ctx, row); err != nil {
			return nil, err
		}
		seeded = append(seeded, *row)
	}

	return seeded, nil
}

// CreateGradeLevel adds a grade to the school in ctx.
func CreateGradeLevel(ctx context.Context, in GradeLevelInput) (*models.GradeLevel, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 20 || !structureCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode grade tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama grade wajib diisi maksimal 50 karakter.")
	}
	if in.Sequence < 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Urutan tidak boleh negatif.")
	}

	row := &models.GradeLevel{
		SchoolID: schoolID,
		Code:     code,
		Name:     name,
		Sequence: in.Sequence,
		Status:   models.StructureStatusActive,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode grade sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// GradeLevels lists the school's grades in display order.
func GradeLevels(ctx context.Context) ([]models.GradeLevel, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.GradeLevel]().
		WhereEq("school_id", schoolID).
		OrderBy("sequence").
		OrderBy("id").
		Get(ctx)
}

// CreateTrack adds a track to the school in ctx.
func CreateTrack(ctx context.Context, in TrackInput) (*models.Track, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 20 || !structureCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode track tidak valid.")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama track wajib diisi maksimal 100 karakter.")
	}
	if !in.Level.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Level track tidak valid.")
	}
	if !in.Type.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe track tidak valid.")
	}

	row := &models.Track{SchoolID: schoolID, Code: code, Name: name, Level: in.Level, Type: in.Type}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode track sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Tracks lists the school's tracks by code.
func Tracks(ctx context.Context) ([]models.Track, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Track]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

// CreateDepartment adds a department to the school in ctx, optionally under a
// parent of the same school.
func CreateDepartment(ctx context.Context, in DepartmentInput) (*models.Department, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama departemen wajib diisi maksimal 100 karakter.")
	}

	if in.ParentID != nil {
		if _, err := model.Query[models.Department]().
			WhereEq("id", *in.ParentID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Departemen induk tidak ditemukan.")
			}

			return nil, err
		}
	}

	row := &models.Department{SchoolID: schoolID, Name: name, ParentID: in.ParentID}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama departemen sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// Departments lists the school's departments by name.
func Departments(ctx context.Context) ([]models.Department, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Department]().WhereEq("school_id", schoolID).OrderBy("name").Get(ctx)
}
