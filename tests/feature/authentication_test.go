package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	appmodels "app/models"
	testkit "app/tests"
)

const testPassword = "rahasia-sekali"

func setPassword(t *testing.T, client *laraveltest.Client, user *appmodels.User) {
	t.Helper()

	hashed, err := hash.Make(client.Context(), testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), user, db.Values{"password": hashed}); err != nil {
		t.Fatal(err)
	}
	user.Password = hashed
}

func TestLoginPageRenders(t *testing.T) {
	client := testkit.New(t)

	client.Get("https://example.com/login").AssertOK()
}

func TestLoginWithValidCredentials(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	setPassword(t, client, &tenant.user)

	client.Post("https://demo.example.com/login", url.Values{
		"email":    {tenant.user.Email},
		"password": {testPassword},
	}).AssertOK()

	client.Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("school.id", tenant.school.ID)
}

func TestLoginWithWrongPassword(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	setPassword(t, client, &tenant.user)

	client.WithoutRedirects().Post("https://demo.example.com/login", url.Values{
		"email":    {tenant.user.Email},
		"password": {"password-salah"},
	}).AssertStatus(302)

	client.WithoutRedirects().Get("https://demo.example.com/account/school").AssertRedirect("/login")
}

func TestLoginIsThrottled(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	setPassword(t, client, &tenant.user)

	form := url.Values{"email": {tenant.user.Email}, "password": {"password-salah"}}
	for range 5 {
		client.Post("https://demo.example.com/login", form)
	}

	client.Post("https://demo.example.com/login", form).AssertStatus(429)
}

func TestLogoutRevokesSession(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	setPassword(t, client, &tenant.user)

	client.Post("https://demo.example.com/login", url.Values{
		"email":    {tenant.user.Email},
		"password": {testPassword},
	})
	client.Post("https://demo.example.com/logout", nil)

	client.WithoutRedirects().Get("https://demo.example.com/account/school").AssertRedirect("/login")
}

func TestUnverifiedUserRedirected(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	if err := model.Update(client.Context(), &tenant.user, db.Values{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().ActingAs(&tenant.user).
		Get("https://demo.example.com/account/school").
		AssertRedirect("/email/verify")
}

func TestVerificationLinkVerifiesEmail(t *testing.T) {
	client := testkit.New(t)
	emails := mailtest.New(client)
	user := client.Create(corefactories.User, func(user *appmodels.User) {
		user.EmailVerifiedAt = nil
	})

	client.ActingAs(&user).Post("https://example.com/email/verification-notification", nil)

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get(link.String()).AssertOK()

	fresh, err := model.Query[appmodels.User]().WhereEq("id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if fresh.EmailVerifiedAt == nil {
		t.Fatal("the email address is still unverified")
	}
}

func TestPasswordResetChangesPassword(t *testing.T) {
	client := testkit.New(t)
	emails := mailtest.New(client)
	user := client.Create(corefactories.User)

	client.Post("https://example.com/forgot-password", url.Values{"email": {user.Email}})

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	const newPassword = "password-baru"
	client.Post("https://example.com/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {newPassword},
		"password_confirmation": {newPassword},
	}).AssertRedirect("/login")

	client.Post("https://example.com/login", url.Values{
		"email":    {user.Email},
		"password": {newPassword},
	}).AssertOK()
}

func TestGuestTenantRouteRedirectsToLogin(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().Get("https://demo.example.com/account/school").AssertRedirect("/login")
}

func TestLoginDoesNotSelectTenantFromBody(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	other := newTenant(t, client, "lain.example.com")
	setPassword(t, client, &tenant.user)

	client.Post("https://demo.example.com/login", url.Values{
		"email":     {tenant.user.Email},
		"password":  {testPassword},
		"school_id": {strconv.FormatInt(other.school.ID, 10)},
	})

	client.Get("https://demo.example.com/account/school").
		AssertOK().
		AssertProp("school.id", tenant.school.ID)
}

func TestSessionDoesNotCrossHosts(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	newTenant(t, client, "lain.example.com")
	setPassword(t, client, &tenant.user)

	client.Post("https://demo.example.com/login", url.Values{
		"email":    {tenant.user.Email},
		"password": {testPassword},
	})

	// The test client's cookie jar is not host-aware, so the session reaches
	// the other host here; membership still refuses it. A browser keeps the
	// cookie host-only.
	client.Get("https://lain.example.com/account/school").AssertForbidden()
}
