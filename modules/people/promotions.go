package people

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/people/models"
	"app/modules/platform"
)

// PermissionPromotionsManage guards promotion batches and graduation.
const PermissionPromotionsManage = "people.promotions.manage"

// CreatePromotionBatch opens a batch from one academic year to the next.
func CreatePromotionBatch(ctx context.Context, fromYearID int64, toYearID *int64) (*models.PromotionBatch, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	from, err := academicYearOfSchool(ctx, schoolID, fromYearID)
	if err != nil {
		return nil, err
	}

	if toYearID != nil {
		to, err := academicYearOfSchool(ctx, schoolID, *toYearID)
		if err != nil {
			return nil, err
		}
		if to.ID == from.ID || !to.StartsOn.After(from.StartsOn) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Tahun tujuan harus setelah tahun asal.")
		}
	}

	row := &models.PromotionBatch{
		SchoolID:           schoolID,
		FromAcademicYearID: from.ID,
		ToAcademicYearID:   toYearID,
		Status:             models.PromotionBatchDraft,
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// PromotionBatches lists the school's batches, newest first.
func PromotionBatches(ctx context.Context) ([]models.PromotionBatch, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.PromotionBatch]().WhereEq("school_id", schoolID).OrderByDesc("id").Get(ctx)
}

// AddPromotionDecision records one student's promote, retain, or graduate
// decision. It does not change enrollment yet.
func AddPromotionDecision(ctx context.Context, batchID, studentID int64, decision models.PromotionDecisionType, toClassID *int64, note string) (*models.PromotionDecision, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	batch, err := promotionBatchRow(ctx, schoolID, batchID)
	if err != nil {
		return nil, err
	}
	if batch.Status != models.PromotionBatchDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Batch sudah difinalisasi.")
	}
	if !decision.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Keputusan tidak valid.")
	}

	student, err := studentRow(ctx, schoolID, studentID)
	if err != nil {
		return nil, err
	}

	active, err := model.Query[models.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("academic_year_id", batch.FromAcademicYearID).
		WhereNull("ended_on").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa tidak memiliki enrollment aktif pada tahun asal.")
		}

		return nil, err
	}

	if decision == models.PromotionDecisionGraduate {
		if toClassID != nil {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kelulusan tidak memiliki kelas tujuan.")
		}
	} else {
		if toClassID == nil {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kelas tujuan wajib diisi.")
		}
		if batch.ToAcademicYearID == nil {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Batch tidak memiliki tahun tujuan.")
		}

		target, err := model.Query[academicsmodels.Class]().WhereEq("id", *toClassID).WhereEq("school_id", schoolID).First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusNotFound, "Kelas tujuan tidak ditemukan.")
			}

			return nil, err
		}
		if target.AcademicYearID != *batch.ToAcademicYearID {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kelas tujuan bukan milik tahun tujuan.")
		}
	}

	note = strings.TrimSpace(note)
	if len(note) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Catatan maksimal 255 karakter.")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	row := &models.PromotionDecision{
		SchoolID:    schoolID,
		BatchID:     batch.ID,
		StudentID:   student.ID,
		FromClassID: active.ClassID,
		ToClassID:   toClassID,
		Decision:    decision,
		Note:        notePtr,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa sudah memiliki keputusan pada batch ini.")
		}

		return nil, err
	}

	return row, nil
}

// PromotionDecisions lists a batch's decisions.
func PromotionDecisions(ctx context.Context, batchID int64) ([]models.PromotionDecision, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	batch, err := promotionBatchRow(ctx, schoolID, batchID)
	if err != nil {
		return nil, err
	}

	return model.Query[models.PromotionDecision]().WhereEq("batch_id", batch.ID).OrderBy("id").Get(ctx)
}

// FinalizePromotionBatch applies every decision in one transaction: the old
// enrollment is closed, then the student is enrolled in the target class or
// marked graduated.
func FinalizePromotionBatch(ctx context.Context, batchID int64) (*models.PromotionBatch, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	batch, err := promotionBatchRow(ctx, schoolID, batchID)
	if err != nil {
		return nil, err
	}
	if batch.Status != models.PromotionBatchDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Batch sudah difinalisasi.")
	}

	decisions, err := model.Query[models.PromotionDecision]().WhereEq("batch_id", batch.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(decisions) == 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Batch belum memiliki keputusan.")
	}

	fromYear, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", batch.FromAcademicYearID).First(ctx)
	if err != nil {
		return nil, err
	}

	var targetStartsOn date.Date
	if batch.ToAcademicYearID != nil {
		target, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", *batch.ToAcademicYearID).First(ctx)
		if err != nil {
			return nil, err
		}
		targetStartsOn = target.StartsOn
	}

	now := date.Now(ctx).UTC()
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for i := range decisions {
			decision := &decisions[i]

			active, err := model.Query[models.Enrollment]().
				WhereEq("student_id", decision.StudentID).
				WhereEq("academic_year_id", fromYear.ID).
				WhereNull("ended_on").
				First(ctx)
			if err != nil {
				return web.Errorf(http.StatusUnprocessableEntity, "Enrollment aktif siswa tidak ditemukan.")
			}
			if err := model.Update(ctx, &active, db.Values{
				"ended_on": fromYear.EndsOn,
				"status":   models.EnrollmentStatusCompleted,
			}); err != nil {
				return err
			}

			if decision.Decision == models.PromotionDecisionGraduate {
				student, err := studentRow(ctx, schoolID, decision.StudentID)
				if err != nil {
					return err
				}
				if err := model.Update(ctx, student, db.Values{"status": models.StudentStatusGraduated, "class_id": nil}); err != nil {
					return err
				}
			} else {
				if decision.ToClassID == nil {
					return web.Errorf(http.StatusUnprocessableEntity, "Kelas tujuan tidak ditemukan.")
				}
				if _, err := EnrollStudent(ctx, decision.StudentID, *decision.ToClassID, EnrollmentInput{
					Type:      models.EnrollmentTypeReturning,
					StartedOn: targetStartsOn,
				}); err != nil {
					return err
				}
			}

			if err := model.Update(ctx, decision, db.Values{"applied_at": now}); err != nil {
				return err
			}
		}

		return model.Update(ctx, batch, db.Values{
			"status":       models.PromotionBatchFinalized,
			"finalized_at": now,
		})
	})
	if err != nil {
		return nil, err
	}

	return batch, nil
}

func academicYearOfSchool(ctx context.Context, schoolID, id int64) (academicsmodels.AcademicYear, error) {
	year, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return year, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return year, err
	}

	return year, nil
}

func promotionBatchRow(ctx context.Context, schoolID, id int64) (*models.PromotionBatch, error) {
	row, err := model.Query[models.PromotionBatch]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Batch promosi tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
