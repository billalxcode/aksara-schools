package platform

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/platform/models"
)

// PermissionAuditView guards reading a school's audit log.
const PermissionAuditView = "platform.audit.view"

// AuditSource is where an audited change came from.
type AuditSource string

const (
	AuditSourceWeb     AuditSource = "web"
	AuditSourceAPI     AuditSource = "api"
	AuditSourceCLI     AuditSource = "cli"
	AuditSourceJob     AuditSource = "job"
	AuditSourceWebhook AuditSource = "webhook"
	AuditSourceSystem  AuditSource = "system"
	AuditSourceSupport AuditSource = "support"
)

// Valid reports whether s is a source the application recognizes.
func (s AuditSource) Valid() bool {
	switch s {
	case AuditSourceWeb, AuditSourceAPI, AuditSourceCLI, AuditSourceJob, AuditSourceWebhook, AuditSourceSystem, AuditSourceSupport:
		return true
	}

	return false
}

var auditActionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// sensitiveAuditKeys are never stored as values.
var sensitiveAuditKeys = map[string]bool{
	"password":              true,
	"password_confirmation": true,
	"token":                 true,
	"secret":                true,
	"remember_token":        true,
	"mfa_secret":            true,
	"mfa_secret_encrypted":  true,
	"authorization":         true,
	"api_key":               true,
}

// AuditEntry describes one event to record. SchoolID falls back to the tenant
// in ctx; a platform event leaves it nil.
type AuditEntry struct {
	SchoolID      *int64
	ActorID       *int64
	ActorType     string
	Action        string
	EntityType    string
	EntityID      string
	Before        any
	After         any
	Reason        string
	IPAddress     string
	UserAgent     string
	CorrelationID string
	Source        AuditSource
}

// RecordAudit appends one audit row. It normalizes the payload through JSON,
// redacts sensitive keys, and records which top-level fields changed.
func RecordAudit(ctx context.Context, entry AuditEntry) (*models.AuditLog, error) {
	if entry.SchoolID == nil {
		if school, ok := SchoolFrom(ctx); ok {
			id := school.ID
			entry.SchoolID = &id
		}
	}

	action := strings.TrimSpace(entry.Action)
	if len(action) > 120 || !auditActionPattern.MatchString(action) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Aksi audit tidak valid.")
	}

	source := entry.Source
	if source == "" {
		source = AuditSourceSystem
	}
	if !source.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sumber audit tidak valid.")
	}

	actorType := strings.TrimSpace(entry.ActorType)
	if actorType == "" {
		actorType = "user"
	}
	if len(actorType) > 20 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe actor maksimal 20 karakter.")
	}

	entityType, err := auditString("Tipe entitas", entry.EntityType, 100)
	if err != nil {
		return nil, err
	}
	entityID, err := auditString("ID entitas", entry.EntityID, 100)
	if err != nil {
		return nil, err
	}
	reason, err := auditString("Alasan", entry.Reason, 255)
	if err != nil {
		return nil, err
	}
	ipAddress, err := auditString("Alamat IP", entry.IPAddress, 45)
	if err != nil {
		return nil, err
	}
	correlationID, err := auditString("Correlation ID", entry.CorrelationID, 100)
	if err != nil {
		return nil, err
	}
	userAgent := strings.TrimSpace(entry.UserAgent)
	if len(userAgent) > 255 {
		userAgent = userAgent[:255]
	}

	before, err := normalizeAuditValue(entry.Before)
	if err != nil {
		return nil, err
	}
	after, err := normalizeAuditValue(entry.After)
	if err != nil {
		return nil, err
	}
	changed := changedAuditFields(before, after)

	row := &models.AuditLog{
		SchoolID:      entry.SchoolID,
		ActorID:       entry.ActorID,
		ActorType:     actorType,
		Action:        action,
		EntityType:    entityType,
		EntityID:      entityID,
		Before:        auditJSON(redactAuditValue(before)),
		After:         auditJSON(redactAuditValue(after)),
		ChangedFields: auditFields(changed),
		Reason:        reason,
		IPAddress:     ipAddress,
		UserAgent:     optionalStringValue(userAgent),
		CorrelationID: correlationID,
		Source:        string(source),
		CreatedAt:     date.Now(ctx).UTC(),
	}
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// AuditFilter narrows the audit rows of one school.
type AuditFilter struct {
	Action     string
	EntityType string
	ActorID    *int64
	Limit      int
}

// AuditLogs returns the school's audit rows, newest first. It never reads
// another school's rows.
func AuditLogs(ctx context.Context, filter AuditFilter) ([]models.AuditLog, error) {
	schoolID, err := SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	query := model.Query[models.AuditLog]().WhereEq("school_id", schoolID)
	if filter.Action != "" {
		query = query.WhereEq("action", filter.Action)
	}
	if filter.EntityType != "" {
		query = query.WhereEq("entity_type", filter.EntityType)
	}
	if filter.ActorID != nil {
		query = query.WhereEq("actor_id", *filter.ActorID)
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	return query.OrderByDesc("id").Limit(limit).Get(ctx)
}

// RedactJSON normalizes value through JSON and masks sensitive keys. Other
// modules use it for payloads they store or log.
func RedactJSON(value any) (any, error) {
	normalized, err := normalizeAuditValue(value)
	if err != nil {
		return nil, err
	}

	return redactAuditValue(normalized), nil
}

func normalizeAuditValue(value any) (any, error) {
	if value == nil {
		return nil, nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	var normalized any
	if err := json.Unmarshal(data, &normalized); err != nil {
		return nil, err
	}

	return normalized, nil
}

func redactAuditValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			if sensitiveAuditKeys[strings.ToLower(key)] {
				out[key] = "[REDACTED]"

				continue
			}
			out[key] = redactAuditValue(item)
		}

		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = redactAuditValue(item)
		}

		return out
	default:
		return value
	}
}

func changedAuditFields(before, after any) []string {
	beforeMap, okBefore := before.(map[string]any)
	afterMap, okAfter := after.(map[string]any)
	if !okBefore || !okAfter {
		return nil
	}

	seen := make(map[string]bool, len(beforeMap)+len(afterMap))
	for key := range beforeMap {
		seen[key] = true
	}
	for key := range afterMap {
		seen[key] = true
	}

	var fields []string
	for key := range seen {
		if !equalAuditValue(beforeMap[key], afterMap[key]) {
			fields = append(fields, key)
		}
	}
	sort.Strings(fields)

	return fields
}

func equalAuditValue(left, right any) bool {
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)

	return leftErr == nil && rightErr == nil && string(leftJSON) == string(rightJSON)
}

func auditJSON(value any) *db.JSON[any] {
	if value == nil {
		return nil
	}
	column := db.NewJSON[any](value)

	return &column
}

func auditFields(fields []string) *db.JSON[[]string] {
	if fields == nil {
		return nil
	}
	column := db.NewJSON(fields)

	return &column
}

func auditString(field, value string, max int) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if len(value) > max {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "%s maksimal %d karakter.", field, max)
	}

	return &value, nil
}

func optionalStringValue(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
