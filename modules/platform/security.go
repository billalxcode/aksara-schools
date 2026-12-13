package platform

import (
	"context"
	"net"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// SecurityHeaders adds baseline response headers. It never overwrites a header
// the handler already set.
type SecurityHeaders struct{}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	if response == nil {
		return nil
	}
	if response.Header == nil {
		response.Header = http.Header{}
	}

	header := response.Header
	setDefaultHeader(header, "X-Content-Type-Options", "nosniff")
	setDefaultHeader(header, "X-Frame-Options", "DENY")
	setDefaultHeader(header, "Referrer-Policy", "strict-origin-when-cross-origin")
	setDefaultHeader(header, "Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	setDefaultHeader(header, "Cross-Origin-Opener-Policy", "same-origin")

	if r.TLS != nil || r.URL.Scheme == "https" {
		setDefaultHeader(header, "Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	return response
}

func setDefaultHeader(header http.Header, key, value string) {
	if header.Get(key) == "" {
		header.Set(key, value)
	}
}

// SecurityEventEntry describes one security event to record. SchoolID falls
// back to the tenant in ctx; a platform event leaves it nil.
type SecurityEventEntry struct {
	SchoolID  *int64
	UserID    *int64
	EventType string
	IPAddress string
	Detail    any
}

var securityEventPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// RecordSecurityEvent appends one event. Detail is normalized through JSON and
// redacted like audit payloads.
func RecordSecurityEvent(ctx context.Context, entry SecurityEventEntry) (*models.SecurityEvent, error) {
	if entry.SchoolID == nil {
		if school, ok := SchoolFrom(ctx); ok {
			id := school.ID
			entry.SchoolID = &id
		}
	}

	eventType := strings.TrimSpace(entry.EventType)
	if len(eventType) > 100 || !securityEventPattern.MatchString(eventType) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe event keamanan tidak valid.")
	}

	ipAddress := strings.TrimSpace(entry.IPAddress)
	if len(ipAddress) > 45 || (ipAddress != "" && net.ParseIP(ipAddress) == nil) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Alamat IP tidak valid.")
	}

	detail, err := normalizeAuditValue(entry.Detail)
	if err != nil {
		return nil, err
	}

	row := &models.SecurityEvent{
		SchoolID:  entry.SchoolID,
		UserID:    entry.UserID,
		EventType: eventType,
		IPAddress: optionalStringValue(ipAddress),
		Detail:    auditJSON(redactAuditValue(detail)),
		CreatedAt: date.Now(ctx).UTC(),
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}
