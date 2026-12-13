package identity_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/identity"
	identitymodels "app/modules/identity/models"
	"app/modules/identity/policies"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	testkit "app/tests"
)

func TestIssueAPIToken(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	plain, token, err := identity.IssueAPIToken(ctx, "  Integrasi  ", nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(plain, "aks_") || len(plain) != 68 {
		t.Fatalf("plaintext = %q, want the aks_ prefix and 68 characters", plain)
	}
	if token.TokenHash == plain {
		t.Fatal("the plaintext token is stored")
	}
	sum := sha256.Sum256([]byte(plain))
	if token.TokenHash != hex.EncodeToString(sum[:]) {
		t.Fatalf("hash = %q, want the SHA-256 of the plaintext", token.TokenHash)
	}
	if token.Name != "Integrasi" || token.SchoolID != m.school.ID || token.UserID != m.user.ID {
		t.Fatalf("token = %+v, want the trimmed name and tenant owner", token)
	}
}

func TestIssueRequiresTenant(t *testing.T) {
	client := testkit.New(t)

	if _, _, err := identity.IssueAPIToken(client.Context(), "Integrasi", nil); err == nil {
		t.Fatal("IssueAPIToken() without a tenant returned no error")
	}
}

func TestIssueRequiresMembership(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	user := client.Create(corefactories.User)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &school), &user)

	_, _, err := identity.IssueAPIToken(ctx, "Integrasi", nil)
	if !isStatus(err, 403) {
		t.Fatalf("error = %v, want 403", err)
	}
}

func TestIssueValidatesNameAndExpiry(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)
	past := time.Now().UTC().Add(-time.Hour)

	if _, _, err := identity.IssueAPIToken(ctx, " ", nil); !isStatus(err, 422) {
		t.Fatalf("empty name error = %v, want 422", err)
	}
	if _, _, err := identity.IssueAPIToken(ctx, strings.Repeat("a", 101), nil); !isStatus(err, 422) {
		t.Fatalf("long name error = %v, want 422", err)
	}
	if _, _, err := identity.IssueAPIToken(ctx, "Integrasi", &past); !isStatus(err, 422) {
		t.Fatalf("past expiry error = %v, want 422", err)
	}
}

func TestAPITokenGuard(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	plain, token, err := identity.IssueAPIToken(ctx, "Integrasi", nil)
	if err != nil {
		t.Fatal(err)
	}

	user, err := identity.APITokenUser(bearerRequest(ctx, plain))
	if err != nil {
		t.Fatal(err)
	}
	if user == nil || user.ID != m.user.ID {
		t.Fatalf("user = %+v, want %d", user, m.user.ID)
	}

	stored, err := model.Query[identitymodels.APIToken]().WhereEq("id", token.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.LastUsedAt == nil {
		t.Fatal("last_used_at is empty")
	}
}

func TestAPITokenGuardRejectsUnknown(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	user, err := identity.APITokenUser(bearerRequest(ctx, "aks_tidakada"))
	if err != nil || user != nil {
		t.Fatalf("guard = (%+v, %v), want (nil, nil)", user, err)
	}
}

func TestAPITokenGuardRejectsExpired(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	plain, token, err := identity.IssueAPIToken(ctx, "Integrasi", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, token, db.Values{"expires_at": time.Now().UTC().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}

	if user, err := identity.APITokenUser(bearerRequest(ctx, plain)); err != nil || user != nil {
		t.Fatalf("guard = (%+v, %v), want (nil, nil) for an expired token", user, err)
	}
}

func TestAPITokenGuardRejectsTenantMismatch(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	plain, _, err := identity.IssueAPIToken(ctx, "Integrasi", nil)
	if err != nil {
		t.Fatal(err)
	}

	other := newMember(t, client)
	otherCtx := auth.WithUser(platform.WithSchool(client.Context(), &other.school), &other.user)

	if user, err := identity.APITokenUser(bearerRequest(otherCtx, plain)); err != nil || user != nil {
		t.Fatalf("guard = (%+v, %v), want (nil, nil) on another tenant", user, err)
	}
}

func TestAPITokenGuardRejectsRevoked(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	plain, token, err := identity.IssueAPIToken(ctx, "Integrasi", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := identity.RevokeAPIToken(ctx, token.ID); err != nil {
		t.Fatal(err)
	}

	if user, err := identity.APITokenUser(bearerRequest(ctx, plain)); err != nil || user != nil {
		t.Fatalf("guard = (%+v, %v), want (nil, nil) after revoke", user, err)
	}
}

func TestRevokeAPIToken(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	_, token, err := identity.IssueAPIToken(ctx, "Integrasi", nil)
	if err != nil {
		t.Fatal(err)
	}

	other := newMember(t, client)
	otherCtx := auth.WithUser(platform.WithSchool(client.Context(), &other.school), &other.user)
	if err := identity.RevokeAPIToken(otherCtx, token.ID); !isStatus(err, 404) {
		t.Fatalf("revoke by another user = %v, want 404", err)
	}

	if err := identity.RevokeAPIToken(ctx, token.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[identitymodels.APIToken]().WhereEq("id", token.ID).First(ctx); !db.IsNotFound(err) {
		t.Fatalf("token still exists: %v", err)
	}
}

func TestTokenHashIsUnique(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &m.school), &m.user)

	_, token, err := identity.IssueAPIToken(ctx, "Integrasi", nil)
	if err != nil {
		t.Fatal(err)
	}

	duplicate := identitymodels.APIToken{SchoolID: m.school.ID, UserID: m.user.ID, Name: "Duplikat", TokenHash: token.TokenHash}
	if err := model.Create(ctx, &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate hash error = %v, want a unique violation", err)
	}
}

func TestManageAPITokensPolicy(t *testing.T) {
	client := testkit.New(t)
	m := newMember(t, client)
	grant(t, client, &m, identity.PermissionAPITokensManage)
	ctx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &m.school), &m.membership), &m.user)

	if allowed, err := auth.Can(ctx, policies.ManageAPITokens()); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}

	other := newMember(t, client)
	otherCtx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &other.school), &other.membership), &other.user)
	if allowed, err := auth.Can(otherCtx, policies.ManageAPITokens()); err != nil || allowed {
		t.Fatalf("Can() without the permission = (%v, %v), want (false, nil)", allowed, err)
	}
}

func bearerRequest(ctx context.Context, plain string) *web.Request {
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "https://demo.example.com/api/me", nil)).
		WithContext(ctx)
	request.Header.Set("Authorization", "Bearer "+plain)

	return request
}
