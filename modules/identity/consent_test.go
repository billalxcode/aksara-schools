package identity_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/identity"
	identityfactories "app/modules/identity/database/factories"
	identitymodels "app/modules/identity/models"
	"app/modules/identity/policies"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	testkit "app/tests"
)

func TestGrantConsent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	consent, err := identity.GrantConsent(ctx, identity.ConsentInput{
		SubjectType: "student",
		SubjectID:   "S-1",
		Purpose:     "photo_publication",
		UserID:      &user.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if consent.SchoolID != school.ID {
		t.Fatalf("school = %d, want %d", consent.SchoolID, school.ID)
	}
	if consent.GrantedAt.IsZero() || consent.RevokedAt != nil {
		t.Fatalf("consent = %+v, want an active grant", consent)
	}
	if consent.UserID == nil || *consent.UserID != user.ID {
		t.Fatalf("user = %v, want %d", consent.UserID, user.ID)
	}
}

func TestGrantConsentIsIdempotent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	input := identity.ConsentInput{SubjectType: "student", SubjectID: "S-1", Purpose: "photo_publication"}
	first, err := identity.GrantConsent(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	second, err := identity.GrantConsent(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	if first.ID != second.ID {
		t.Fatalf("grants = %d then %d, want the same active row", first.ID, second.ID)
	}

	count, err := model.Query[identitymodels.Consent]().WhereEq("school_id", school.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("consent rows = %d, want 1", count)
	}
}

func TestGrantAfterRevokeKeepsHistory(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	input := identity.ConsentInput{SubjectType: "student", SubjectID: "S-1", Purpose: "photo_publication"}
	first, err := identity.GrantConsent(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := identity.RevokeConsent(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := identity.GrantConsent(ctx, input)
	if err != nil {
		t.Fatal(err)
	}

	if second.ID == first.ID {
		t.Fatal("the regrant reused the revoked row")
	}

	count, err := model.Query[identitymodels.Consent]().WhereEq("school_id", school.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("consent rows = %d, want a revoked row and an active row", count)
	}

	has, err := identity.HasConsent(ctx, "student", "S-1", "photo_publication")
	if err != nil || !has {
		t.Fatalf("HasConsent() = (%v, %v), want (true, nil)", has, err)
	}
}

func TestRevokeConsent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	consent, err := identity.GrantConsent(ctx, identity.ConsentInput{SubjectType: "student", SubjectID: "S-1", Purpose: "photo_publication"})
	if err != nil {
		t.Fatal(err)
	}

	revoked, err := identity.RevokeConsent(ctx, consent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if revoked.RevokedAt == nil {
		t.Fatal("revoked_at is empty")
	}

	has, err := identity.HasConsent(ctx, "student", "S-1", "photo_publication")
	if err != nil || has {
		t.Fatalf("HasConsent() = (%v, %v), want (false, nil)", has, err)
	}
}

func TestRevokeConsentTwice(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	consent, err := identity.GrantConsent(ctx, identity.ConsentInput{SubjectType: "student", SubjectID: "S-1", Purpose: "photo_publication"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := identity.RevokeConsent(ctx, consent.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := identity.RevokeConsent(ctx, consent.ID); !isStatus(err, 422) {
		t.Fatalf("second revoke error = %v, want 422", err)
	}
}

func TestRevokeConsentIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	consent, err := identity.GrantConsent(ctxA, identity.ConsentInput{SubjectType: "student", SubjectID: "S-1", Purpose: "photo_publication"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := identity.RevokeConsent(ctxB, consent.ID); !isStatus(err, 404) {
		t.Fatalf("cross-school revoke error = %v, want 404", err)
	}
}

func TestHasConsentRequiresTenant(t *testing.T) {
	if _, err := identity.HasConsent(context.Background(), "student", "S-1", "photo_publication"); err == nil {
		t.Fatal("HasConsent() without a tenant returned no error")
	}
}

func TestActiveConsentIsUnique(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	existing := client.Create(identityfactories.Consent.For("school", school))

	duplicate := identitymodels.Consent{
		SchoolID:    school.ID,
		SubjectType: existing.SubjectType,
		SubjectID:   existing.SubjectID,
		Purpose:     existing.Purpose,
		GrantedAt:   time.Now().UTC(),
	}
	if err := model.Create(ctx, &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate consent error = %v, want a unique violation", err)
	}
}

func TestConsentsOfIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := identity.GrantConsent(ctxA, identity.ConsentInput{SubjectType: "student", SubjectID: "S-1", Purpose: "photo_publication"}); err != nil {
		t.Fatal(err)
	}
	if _, err := identity.GrantConsent(ctxB, identity.ConsentInput{SubjectType: "student", SubjectID: "S-1", Purpose: "photo_publication"}); err != nil {
		t.Fatal(err)
	}

	rows, err := identity.ConsentsOf(ctxA, "student", "S-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].SchoolID != schoolA.ID {
		t.Fatalf("rows = %+v, want only school A", rows)
	}
}

func TestConsentInputValidation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	cases := map[string]identity.ConsentInput{
		"empty subject type": {SubjectID: "S-1", Purpose: "photo"},
		"uppercase type":     {SubjectType: "Student", SubjectID: "S-1", Purpose: "photo"},
		"empty purpose":      {SubjectType: "student", SubjectID: "S-1"},
		"space in id":        {SubjectType: "student", SubjectID: "S 1", Purpose: "photo"},
		"empty id":           {SubjectType: "student", Purpose: "photo"},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := identity.GrantConsent(ctx, in); !isStatus(err, 422) {
				t.Fatalf("GrantConsent() error = %v, want 422", err)
			}
		})
	}
}

func TestManageConsentsPolicy(t *testing.T) {
	client := testkit.New(t)

	member := newMember(t, client)
	grant(t, client, &member, "identity.consents.manage")
	ctx := auth.WithUser(identity.WithMembership(client.Context(), &member.membership), &member.user)
	if allowed, err := auth.Can(ctx, policies.ManageConsents()); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}

	other := newMember(t, client)
	otherCtx := auth.WithUser(identity.WithMembership(client.Context(), &other.membership), &other.user)
	if allowed, err := auth.Can(otherCtx, policies.ManageConsents()); err != nil || allowed {
		t.Fatalf("Can() without the permission = (%v, %v), want (false, nil)", allowed, err)
	}
}
