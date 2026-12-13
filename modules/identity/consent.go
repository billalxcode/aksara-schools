package identity

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/identity/models"
	"app/modules/platform"
)

var (
	consentKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	consentIDPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// ConsentInput describes one consent grant.
type ConsentInput struct {
	SubjectType string
	SubjectID   string
	Purpose     string
	UserID      *int64
}

// GrantConsent records consent for the school in ctx. Granting an active
// consent again returns the existing row.
func GrantConsent(ctx context.Context, in ConsentInput) (*models.Consent, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	subjectType, err := consentKey("Tipe subjek", in.SubjectType, 50)
	if err != nil {
		return nil, err
	}
	purpose, err := consentKey("Tujuan", in.Purpose, 100)
	if err != nil {
		return nil, err
	}
	subjectID := strings.TrimSpace(in.SubjectID)
	if len(subjectID) > 100 || !consentIDPattern.MatchString(subjectID) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "ID subjek tidak valid.")
	}

	existing, err := activeConsent(ctx, schoolID, subjectType, subjectID, purpose)
	if err != nil || existing != nil {
		return existing, err
	}

	consent := &models.Consent{
		SchoolID:    schoolID,
		UserID:      in.UserID,
		SubjectType: subjectType,
		SubjectID:   subjectID,
		Purpose:     purpose,
		GrantedAt:   date.Now(ctx).UTC(),
	}
	if err := model.Create(ctx, consent); err != nil {
		if db.IsUniqueViolation(err) {
			return activeConsent(ctx, schoolID, subjectType, subjectID, purpose)
		}

		return nil, err
	}

	return consent, nil
}

// RevokeConsent ends an active consent of the school in ctx.
func RevokeConsent(ctx context.Context, consentID int64) (*models.Consent, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	consent, err := model.Query[models.Consent]().
		WhereEq("id", consentID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Consent tidak ditemukan.")
		}

		return nil, err
	}
	if consent.RevokedAt != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Consent sudah dicabut.")
	}

	if err := model.Update(ctx, &consent, db.Values{"revoked_at": date.Now(ctx).UTC()}); err != nil {
		return nil, err
	}

	return &consent, nil
}

// HasConsent reports whether the school in ctx has an active consent for the
// subject and purpose.
func HasConsent(ctx context.Context, subjectType, subjectID, purpose string) (bool, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return false, err
	}

	return model.Query[models.Consent]().
		WhereEq("school_id", schoolID).
		WhereEq("subject_type", subjectType).
		WhereEq("subject_id", subjectID).
		WhereEq("purpose", purpose).
		WhereNull("revoked_at").
		Exists(ctx)
}

// ConsentsOf lists all consent rows of one subject in the school in ctx,
// newest first, including revoked ones.
func ConsentsOf(ctx context.Context, subjectType, subjectID string) ([]models.Consent, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.Consent]().
		WhereEq("school_id", schoolID).
		WhereEq("subject_type", subjectType).
		WhereEq("subject_id", subjectID).
		OrderByDesc("id").
		Get(ctx)
}

func activeConsent(ctx context.Context, schoolID int64, subjectType, subjectID, purpose string) (*models.Consent, error) {
	row, err := model.Query[models.Consent]().
		WhereEq("school_id", schoolID).
		WhereEq("subject_type", subjectType).
		WhereEq("subject_id", subjectID).
		WhereEq("purpose", purpose).
		WhereNull("revoked_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &row, nil
}

func consentKey(label, value string, max int) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) > max || !consentKeyPattern.MatchString(value) {
		return "", web.Errorf(http.StatusUnprocessableEntity, "%s tidak valid.", label)
	}

	return value, nil
}
