package platform_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func TestSecurityHeaders(t *testing.T) {
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "http://example.com/", nil))

	response := (platform.SecurityHeaders{}).Handle(request, func(*web.Request) *web.Response {
		return web.NoContent()
	})

	want := map[string]string{
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "DENY",
		"Referrer-Policy":            "strict-origin-when-cross-origin",
		"Permissions-Policy":         "camera=(), microphone=(), geolocation=()",
		"Cross-Origin-Opener-Policy": "same-origin",
	}
	for key, value := range want {
		if got := response.Header.Get(key); got != value {
			t.Errorf("%s = %q, want %q", key, got, value)
		}
	}

	if got := response.Header.Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS = %q, want it absent on HTTP", got)
	}
}

func TestSecurityHeadersKeepsExisting(t *testing.T) {
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "http://example.com/", nil))

	response := (platform.SecurityHeaders{}).Handle(request, func(*web.Request) *web.Response {
		response := web.NoContent()
		response.Header.Set("X-Frame-Options", "SAMEORIGIN")

		return response
	})

	if got := response.Header.Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q, want the handler's value", got)
	}
}

func TestSecurityHeadersHSTSOnlyOnHTTPS(t *testing.T) {
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "https://example.com/", nil))

	response := (platform.SecurityHeaders{}).Handle(request, func(*web.Request) *web.Response {
		return web.NoContent()
	})

	if got := response.Header.Get("Strict-Transport-Security"); got == "" {
		t.Fatal("HSTS is missing on HTTPS")
	}
}

func TestRecordSecurityEvent(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	user := client.Create(corefactories.User)
	ctx := platform.WithSchool(client.Context(), &school)

	event, err := platform.RecordSecurityEvent(ctx, platform.SecurityEventEntry{
		UserID:    &user.ID,
		EventType: "auth.login_failed",
		IPAddress: "127.0.0.1",
		Detail:    map[string]any{"reason": "password"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if event.SchoolID == nil || *event.SchoolID != school.ID {
		t.Fatalf("school = %v, want %d from context", event.SchoolID, school.ID)
	}
	if event.UserID == nil || *event.UserID != user.ID {
		t.Fatalf("user = %v, want %d", event.UserID, user.ID)
	}
	if event.IPAddress == nil || *event.IPAddress != "127.0.0.1" {
		t.Fatalf("ip = %v, want 127.0.0.1", event.IPAddress)
	}
	if event.CreatedAt.IsZero() {
		t.Fatal("created_at is zero")
	}
}

func TestRecordSecurityEventWithoutTenant(t *testing.T) {
	client := testkit.New(t)

	event, err := platform.RecordSecurityEvent(client.Context(), platform.SecurityEventEntry{EventType: "access.denied"})
	if err != nil {
		t.Fatal(err)
	}
	if event.SchoolID != nil {
		t.Fatalf("school = %v, want nil for a platform event", event.SchoolID)
	}
}

func TestRecordSecurityEventRedactsDetail(t *testing.T) {
	client := testkit.New(t)

	event, err := platform.RecordSecurityEvent(client.Context(), platform.SecurityEventEntry{
		EventType: "auth.login_failed",
		Detail:    map[string]any{"password": "rahasia", "nested": map[string]any{"token": "abc", "city": "Bandung"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	detail, ok := event.Detail.V.(map[string]any)
	if !ok {
		t.Fatalf("detail = %T, want a map", event.Detail.V)
	}
	if detail["password"] != "[REDACTED]" {
		t.Fatalf("password = %v, want [REDACTED]", detail["password"])
	}
	nested, ok := detail["nested"].(map[string]any)
	if !ok || nested["token"] != "[REDACTED]" || nested["city"] != "Bandung" {
		t.Fatalf("nested = %+v, want the token redacted and city kept", detail["nested"])
	}
}

func TestRecordSecurityEventRejectsInvalidType(t *testing.T) {
	client := testkit.New(t)

	for _, eventType := range []string{"", "Login", "auth..failed", "auth.login_failed!"} {
		if _, err := platform.RecordSecurityEvent(client.Context(), platform.SecurityEventEntry{EventType: eventType}); !isStatus(err, 422) {
			t.Errorf("RecordSecurityEvent(%q) error = %v, want 422", eventType, err)
		}
	}
}

func TestRecordSecurityEventRejectsInvalidIP(t *testing.T) {
	client := testkit.New(t)

	if _, err := platform.RecordSecurityEvent(client.Context(), platform.SecurityEventEntry{
		EventType: "access.denied",
		IPAddress: "999.1.1.1",
	}); !isStatus(err, 422) {
		t.Fatalf("RecordSecurityEvent() error = %v, want 422", err)
	}
}

func TestSecurityEventsAreSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	if _, err := platform.RecordSecurityEvent(ctxA, platform.SecurityEventEntry{EventType: "access.denied"}); err != nil {
		t.Fatal(err)
	}
	if _, err := platform.RecordSecurityEvent(ctxB, platform.SecurityEventEntry{EventType: "access.denied"}); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[platformmodels.SecurityEvent]().WhereEq("school_id", schoolA.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("school A events = %d, want 1", count)
	}
}
