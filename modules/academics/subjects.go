package academics

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/academics/models"
	"app/modules/platform"
)

// PermissionSubjectsManage guards changes to a school's subjects.
const PermissionSubjectsManage = "academics.subjects.manage"

var (
	subjectCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	subjectKeyPattern  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// SubjectGradeInput scopes a subject to one grade and optional track.
type SubjectGradeInput struct {
	GradeLevelID int64
	TrackID      *int64
}

// SubjectInput describes a subject.
type SubjectInput struct {
	Code                 string
	Name                 string
	ShortName            string
	Description          string
	CurriculumID         *int64
	DepartmentID         *int64
	Type                 models.SubjectType
	WeeklyPeriods        int
	RequiresDoublePeriod bool
	RequiresLab          bool
	RoomType             string
	Grades               []SubjectGradeInput
}

// CreateSubject stores a subject and its grade scopes in one transaction.
func CreateSubject(ctx context.Context, in SubjectInput) (*models.Subject, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(in.Code)
	if len(code) > 30 || !subjectCodePattern.MatchString(code) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kode mapel tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama mapel wajib diisi maksimal 100 karakter.")
	}

	shortName, err := optionalText("Nama pendek", in.ShortName, 30)
	if err != nil {
		return nil, err
	}
	description, err := optionalText("Deskripsi", in.Description, 5000)
	if err != nil {
		return nil, err
	}

	if in.CurriculumID != nil {
		if _, err := model.Query[models.Curriculum]().WhereEq("id", *in.CurriculumID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Kurikulum tidak ditemukan.")
			}

			return nil, err
		}
	}
	if in.DepartmentID != nil {
		if _, err := model.Query[models.Department]().WhereEq("id", *in.DepartmentID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Departemen tidak ditemukan.")
			}

			return nil, err
		}
	}

	subjectType := in.Type
	if subjectType == "" {
		subjectType = models.SubjectTypeCore
	}
	if !subjectType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe mapel tidak valid.")
	}

	if in.WeeklyPeriods < 1 || in.WeeklyPeriods > 40 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Jam per minggu harus 1 sampai 40.")
	}

	roomType, err := optionalText("Tipe ruangan", in.RoomType, 40)
	if err != nil {
		return nil, err
	}
	if roomType != nil && !subjectKeyPattern.MatchString(*roomType) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe ruangan tidak valid.")
	}

	grades, err := normalizeSubjectGrades(ctx, schoolID, in.Grades)
	if err != nil {
		return nil, err
	}

	var subject *models.Subject
	err = db.Transaction(ctx, func(ctx context.Context) error {
		subject = &models.Subject{
			SchoolID:             schoolID,
			CurriculumID:         in.CurriculumID,
			DepartmentID:         in.DepartmentID,
			Code:                 code,
			Name:                 name,
			ShortName:            shortName,
			Description:          description,
			Type:                 subjectType,
			WeeklyPeriods:        in.WeeklyPeriods,
			RequiresDoublePeriod: in.RequiresDoublePeriod,
			RequiresLab:          in.RequiresLab,
			RoomType:             roomType,
			Status:               models.StructureStatusActive,
		}
		if err := model.Create(ctx, subject); err != nil {
			if db.IsUniqueViolation(err) {
				return web.Errorf(http.StatusUnprocessableEntity, "Kode mapel sudah dipakai.")
			}

			return err
		}

		for i := range grades {
			grades[i].SchoolID = schoolID
			grades[i].SubjectID = subject.ID
			if err := model.Create(ctx, &grades[i]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return subject, nil
}

// Subjects lists the school's subjects by code.
func Subjects(ctx context.Context) ([]models.Subject, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Subject]().WhereEq("school_id", schoolID).OrderBy("code").Get(ctx)
}

func normalizeSubjectGrades(ctx context.Context, schoolID int64, inputs []SubjectGradeInput) ([]models.SubjectGrade, error) {
	if len(inputs) == 0 || len(inputs) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Scope grade harus 1 sampai 50.")
	}

	seen := make(map[string]bool, len(inputs))
	grades := make([]models.SubjectGrade, 0, len(inputs))
	for _, input := range inputs {
		if _, err := model.Query[models.GradeLevel]().
			WhereEq("id", input.GradeLevelID).
			WhereEq("school_id", schoolID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Grade level tidak ditemukan.")
			}

			return nil, err
		}

		key := strconv.FormatInt(input.GradeLevelID, 10)
		var trackID *int64
		if input.TrackID != nil {
			track, err := model.Query[models.Track]().
				WhereEq("id", *input.TrackID).
				WhereEq("school_id", schoolID).
				First(ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return nil, web.Errorf(http.StatusNotFound, "Track tidak ditemukan.")
				}

				return nil, err
			}
			trackID = &track.ID
			key += ":" + strconv.FormatInt(track.ID, 10)
		}

		if seen[key] {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Scope grade/track duplikat.")
		}
		seen[key] = true

		grades = append(grades, models.SubjectGrade{GradeLevelID: input.GradeLevelID, TrackID: trackID})
	}

	return grades, nil
}

func optionalText(label, value string, max int) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if len(value) > max {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "%s maksimal %d karakter.", label, max)
	}

	return &value, nil
}
