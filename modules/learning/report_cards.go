package learning

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

// PermissionReportCardsManage guards report card generation and publishing.
const PermissionReportCardsManage = "learning.report_cards.manage"

// GenerateReportCard builds or refreshes a draft report card from the
// student's grade entries for one term.
func GenerateReportCard(ctx context.Context, studentID, termID int64, generatedBy *int64) (*models.ReportCard, error) {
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

	term, err := model.Query[academicsmodels.Term]().WhereEq("id", termID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
		}

		return nil, err
	}

	enrollment, err := model.Query[peoplemodels.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("academic_year_id", term.AcademicYearID).
		WhereNull("ended_on").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa tidak memiliki enrollment aktif pada tahun ajaran ini.")
		}

		return nil, err
	}

	existing, err := model.Query[models.ReportCard]().
		WhereEq("student_id", student.ID).
		WhereEq("term_id", term.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil && existing.Status != models.ReportCardStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Rapor sudah dipublikasikan.")
	}

	grades, err := model.Query[models.GradeEntry]().
		WhereEq("school_id", schoolID).
		WhereEq("student_id", student.ID).
		WhereEq("term_id", term.ID).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx).UTC()
	var card *models.ReportCard
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if existing.ID != 0 {
			card = &existing
			if _, err := model.Query[models.ReportCardLine]().WhereEq("report_card_id", card.ID).Delete(ctx); err != nil {
				return err
			}
			if err := model.Update(ctx, card, db.Values{
				"class_id":         enrollment.ClassID,
				"academic_year_id": term.AcademicYearID,
				"generated_by":     generatedBy,
				"generated_at":     now,
			}); err != nil {
				return err
			}
		} else {
			card = &models.ReportCard{
				SchoolID:       schoolID,
				StudentID:      student.ID,
				ClassID:        enrollment.ClassID,
				AcademicYearID: term.AcademicYearID,
				TermID:         term.ID,
				Status:         models.ReportCardStatusDraft,
				GeneratedBy:    generatedBy,
				GeneratedAt:    &now,
			}
			if err := model.Create(ctx, card); err != nil {
				return err
			}
		}

		for _, grade := range grades {
			line := &models.ReportCardLine{
				SchoolID:     schoolID,
				ReportCardID: card.ID,
				SubjectID:    grade.SubjectID,
				NumericScore: grade.NumericScore,
				LetterGrade:  grade.LetterGrade,
				Competency:   grade.Competency,
				Narrative:    grade.Narrative,
			}
			if err := model.Create(ctx, line); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return card, nil
}

// PublishReportCard releases a draft report card.
func PublishReportCard(ctx context.Context, id int64) (*models.ReportCard, error) {
	row, err := reportCardRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.ReportCardStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Rapor tidak dapat dipublikasikan.")
	}

	if err := model.Update(ctx, row, db.Values{
		"status":       models.ReportCardStatusPublished,
		"published_at": date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return row, nil
}

// ReportCards lists the school's report cards, optionally by class and term.
func ReportCards(ctx context.Context, classID, termID int64) ([]models.ReportCard, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.ReportCard]().WhereEq("school_id", schoolID)
	if classID != 0 {
		if _, err := model.Query[academicsmodels.Class]().WhereEq("id", classID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Kelas tidak ditemukan.")
			}

			return nil, err
		}
		query = query.WhereEq("class_id", classID)
	}
	if termID != 0 {
		if _, err := model.Query[academicsmodels.Term]().WhereEq("id", termID).WhereEq("school_id", schoolID).First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
			}

			return nil, err
		}
		query = query.WhereEq("term_id", termID)
	}

	return query.OrderByDesc("id").Get(ctx)
}

// ReportCard returns one student's report card for a term with its lines.
func ReportCard(ctx context.Context, studentID, termID int64) (*models.ReportCard, error) {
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

	term, err := model.Query[academicsmodels.Term]().WhereEq("id", termID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Semester tidak ditemukan.")
		}

		return nil, err
	}

	card, err := model.Query[models.ReportCard]().
		WhereEq("school_id", schoolID).
		WhereEq("student_id", student.ID).
		WhereEq("term_id", term.ID).
		With("lines").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rapor tidak ditemukan.")
		}

		return nil, err
	}

	return &card, nil
}

func reportCardRow(ctx context.Context, id int64) (*models.ReportCard, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.ReportCard]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rapor tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
