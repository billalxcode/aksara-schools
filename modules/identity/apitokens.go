package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/identity/models"
	"app/modules/platform"
)

const (
	// PermissionAPITokensManage guards issuing and revoking API tokens.
	PermissionAPITokensManage = "identity.api_tokens.manage"
	apiTokenPrefix            = "aks_"
)

// IssueAPIToken creates a tenant-scoped token for the current user and
// returns its plaintext exactly once.
func IssueAPIToken(ctx context.Context, name string, expiresAt *time.Time) (string, *models.APIToken, error) {
	schoolID, me, err := tokenActor(ctx)
	if err != nil {
		return "", nil, err
	}

	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 {
		return "", nil, web.Errorf(http.StatusUnprocessableEntity, "Nama token wajib diisi maksimal 100 karakter.")
	}

	var expires *time.Time
	if expiresAt != nil {
		value := expiresAt.UTC()
		if !value.After(date.Now(ctx)) {
			return "", nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal kedaluwarsa harus di masa depan.")
		}
		expires = &value
	}

	plain, err := newAPIToken()
	if err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256([]byte(plain))

	token := &models.APIToken{
		SchoolID:  schoolID,
		UserID:    me.ID,
		Name:      name,
		TokenHash: hex.EncodeToString(sum[:]),
		ExpiresAt: expires,
	}
	if err := model.Create(ctx, token); err != nil {
		return "", nil, err
	}

	return plain, token, nil
}

// RevokeAPIToken deletes one of the current user's tokens.
func RevokeAPIToken(ctx context.Context, tokenID int64) error {
	schoolID, me, err := tokenActor(ctx)
	if err != nil {
		return err
	}

	token, err := model.Query[models.APIToken]().
		WhereEq("id", tokenID).
		WhereEq("school_id", schoolID).
		WhereEq("user_id", me.ID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Errorf(http.StatusNotFound, "Token tidak ditemukan.")
		}

		return err
	}

	return model.Delete(ctx, &token)
}

// APITokenUser is the stateless request guard for auth.Via. It accepts a
// bearer token that belongs to the school resolved from the host or header.
func APITokenUser(r *web.Request) (*appmodels.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(plain))
	token, err := model.Query[models.APIToken]().
		WhereEq("token_hash", hex.EncodeToString(sum[:])).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	if token.ExpiresAt != nil && !token.ExpiresAt.After(date.Now(r)) {
		return nil, nil
	}
	if school, ok := platform.SchoolFrom(r); ok && school.ID != token.SchoolID {
		return nil, nil
	}

	user, err := model.Query[appmodels.User]().WhereEq("id", token.UserID).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	if err := model.Update(r, &token, db.Values{"last_used_at": date.Now(r).UTC()}); err != nil {
		return nil, err
	}

	return &user, nil
}

func tokenActor(ctx context.Context) (int64, *appmodels.User, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return 0, nil, err
	}

	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return 0, nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	active, err := model.Query[models.SchoolMembership]().
		WhereEq("school_id", schoolID).
		WhereEq("user_id", me.ID).
		WhereEq("status", models.MembershipStatusActive).
		Exists(ctx)
	if err != nil {
		return 0, nil, err
	}
	if !active {
		return 0, nil, web.Errorf(http.StatusForbidden, "Anda bukan anggota aktif sekolah ini.")
	}

	return schoolID, me, nil
}

func newAPIToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return apiTokenPrefix + hex.EncodeToString(buf), nil
}
