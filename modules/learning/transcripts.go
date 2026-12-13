package learning

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	academicsmodels "app/modules/academics/models"
	"app/modules/learning/models"
	peoplemodels "app/modules/people/models"
	"app/modules/platform"
)

// PermissionTranscriptsManage guards transcript generation and publishing.
const PermissionTranscriptsManage = "learning.transcripts.manage"

// GenerateTranscript builds or refreshes a draft transcript from the student's
// grade entries across the year's terms.
func GenerateTranscript(ctx context.Context, studentID, academicYearID int64, generatedBy *int64) (*models.Transcript, error) {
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

	year, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", academicYearID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return nil, err
	}

	enrolled, err := model.Query[peoplemodels.Enrollment]().
		WhereEq("student_id", student.ID).
		WhereEq("academic_year_id", year.ID).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !enrolled {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Siswa belum pernah terdaftar pada tahun ajaran ini.")
	}

	terms, err := model.Query[academicsmodels.Term]().WhereEq("academic_year_id", year.ID).Get(ctx)
	if err != nil {
		return nil, err
	}

	var grades []models.GradeEntry
	if len(terms) > 0 {
		termIDs := make([]int64, len(terms))
		for i, term := range terms {
			termIDs[i] = term.ID
		}

		grades, err = model.Query[models.GradeEntry]().
			WhereEq("school_id", schoolID).
			WhereEq("student_id", student.ID).
			WhereIn("term_id", termIDs).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return nil, err
		}
	}

	type subjectAggregate struct {
		total     numeric.Decimal
		count     int
		letter    *string
		narrative *string
	}
	aggregates := make(map[int64]*subjectAggregate, len(grades))
	for _, grade := range grades {
		aggregate, ok := aggregates[grade.SubjectID]
		if !ok {
			aggregate = &subjectAggregate{}
			aggregates[grade.SubjectID] = aggregate
		}
		if grade.NumericScore != nil {
			aggregate.total = aggregate.total.Add(*grade.NumericScore)
			aggregate.count++
		}
		if grade.LetterGrade != nil {
			aggregate.letter = grade.LetterGrade
		}
		if grade.Narrative != nil {
			aggregate.narrative = grade.Narrative
		}
	}

	subjects := make([]int64, 0, len(aggregates))
	for subjectID := range aggregates {
		subjects = append(subjects, subjectID)
	}
	slices.Sort(subjects)

	existing, err := model.Query[models.Transcript]().
		WhereEq("student_id", student.ID).
		WhereEq("academic_year_id", year.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil && existing.Status != models.TranscriptStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Transkrip sudah dipublikasikan.")
	}

	now := date.Now(ctx).UTC()
	var transcript *models.Transcript
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if existing.ID != 0 {
			transcript = &existing
			if _, err := model.Query[models.TranscriptLine]().WhereEq("transcript_id", transcript.ID).Delete(ctx); err != nil {
				return err
			}
			if err := model.Update(ctx, transcript, db.Values{
				"generated_by": generatedBy,
				"generated_at": now,
			}); err != nil {
				return err
			}
		} else {
			transcript = &models.Transcript{
				SchoolID:       schoolID,
				StudentID:      student.ID,
				AcademicYearID: year.ID,
				Status:         models.TranscriptStatusDraft,
				GeneratedBy:    generatedBy,
				GeneratedAt:    &now,
			}
			if err := model.Create(ctx, transcript); err != nil {
				return err
			}
		}

		for _, subjectID := range subjects {
			aggregate := aggregates[subjectID]
			line := &models.TranscriptLine{
				SchoolID:     schoolID,
				TranscriptID: transcript.ID,
				SubjectID:    subjectID,
				LetterGrade:  aggregate.letter,
				Narrative:    aggregate.narrative,
			}
			if aggregate.count > 0 {
				average := aggregate.total.Div(numeric.FromInt(int64(aggregate.count)), 2).Round(2)
				line.NumericScore = &average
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

	return transcript, nil
}

// PublishTranscript releases a draft transcript.
func PublishTranscript(ctx context.Context, id int64) (*models.Transcript, error) {
	row, err := transcriptRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.Status != models.TranscriptStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Transkrip tidak dapat dipublikasikan.")
	}

	if err := model.Update(ctx, row, db.Values{
		"status":       models.TranscriptStatusPublished,
		"published_at": date.Now(ctx).UTC(),
	}); err != nil {
		return nil, err
	}

	return row, nil
}

// Transcripts lists a student's transcripts, newest first.
func Transcripts(ctx context.Context, studentID int64) ([]models.Transcript, error) {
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

	return model.Query[models.Transcript]().WhereEq("student_id", student.ID).OrderByDesc("id").Get(ctx)
}

// Transcript returns one student's transcript for a year with its lines.
func Transcript(ctx context.Context, studentID, academicYearID int64) (*models.Transcript, error) {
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

	year, err := model.Query[academicsmodels.AcademicYear]().WhereEq("id", academicYearID).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Tahun ajaran tidak ditemukan.")
		}

		return nil, err
	}

	row, err := model.Query[models.Transcript]().
		WhereEq("school_id", schoolID).
		WhereEq("student_id", student.ID).
		WhereEq("academic_year_id", year.ID).
		With("lines").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Transkrip tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}

func transcriptRow(ctx context.Context, id int64) (*models.Transcript, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.Transcript]().WhereEq("id", id).WhereEq("school_id", schoolID).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Transkrip tidak ditemukan.")
		}

		return nil, err
	}

	return &row, nil
}
