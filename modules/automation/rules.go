package automation

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/automation/models"
	"app/modules/platform"
)

// PermissionRulesManage guards creating and changing automation rules.
const PermissionRulesManage = "automation.rules.manage"

// RuleInput describes an automation rule.
type RuleInput struct {
	Name       string
	EventType  string
	Conditions []models.RuleCondition
	Actions    []models.RuleAction
	Enabled    *bool
}

// CreateRule stores an enabled rule for the school in ctx.
func CreateRule(ctx context.Context, in RuleInput) (*models.AutomationRule, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	rule, err := validateRule(in)
	if err != nil {
		return nil, err
	}

	rule.SchoolID = schoolID
	rule.IsEnabled = true
	if in.Enabled != nil {
		rule.IsEnabled = *in.Enabled
	}

	if err := model.Create(ctx, &rule); err != nil {
		return nil, err
	}

	return &rule, nil
}

// UpdateRule changes a rule of the school in ctx.
func UpdateRule(ctx context.Context, ruleID int64, in RuleInput) (*models.AutomationRule, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	rule, err := ruleRow(ctx, schoolID, ruleID)
	if err != nil {
		return nil, err
	}

	validated, err := validateRule(in)
	if err != nil {
		return nil, err
	}

	values := db.Values{
		"name":       validated.Name,
		"event_type": validated.EventType,
		"conditions": validated.Conditions,
		"actions":    validated.Actions,
	}
	if in.Enabled != nil {
		values["is_enabled"] = *in.Enabled
	}

	if err := model.Update(ctx, rule, values); err != nil {
		return nil, err
	}

	return rule, nil
}

// DeleteRule removes a rule of the school in ctx.
func DeleteRule(ctx context.Context, ruleID int64) error {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return err
	}

	rule, err := ruleRow(ctx, schoolID, ruleID)
	if err != nil {
		return err
	}

	return model.Delete(ctx, rule)
}

// Rules lists the school's automation rules.
func Rules(ctx context.Context) ([]models.AutomationRule, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.AutomationRule]().WhereEq("school_id", schoolID).OrderBy("name").Get(ctx)
}

// AutomationEvent is a domain event handed to the rules engine.
type AutomationEvent struct {
	Type    string
	Payload map[string]any
}

// DispatchResult counts what the rules engine did with one event.
type DispatchResult struct {
	Matched  int
	Executed int
	Skipped  int
	Failed   int
}

// DispatchEvent runs every enabled rule of the school that matches the event
// type and conditions. It returns the first action error after processing all
// rules.
func DispatchEvent(ctx context.Context, event AutomationEvent) (DispatchResult, error) {
	var result DispatchResult

	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return result, err
	}

	eventType := strings.TrimSpace(event.Type)
	if len(eventType) > 100 || !notificationTypePattern.MatchString(eventType) {
		return result, web.Errorf(http.StatusUnprocessableEntity, "Tipe event tidak valid.")
	}
	if event.Payload == nil {
		event.Payload = map[string]any{}
	}

	rules, err := model.Query[models.AutomationRule]().
		WhereEq("school_id", schoolID).
		WhereEq("event_type", eventType).
		WhereEq("is_enabled", true).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return result, err
	}

	var firstErr error
	for _, rule := range rules {
		if !conditionsMatch(rule.Conditions.V, event.Payload) {
			result.Skipped++

			continue
		}

		result.Matched++
		if err := runRuleActions(ctx, &rule, event); err != nil {
			result.Failed++
			if firstErr == nil {
				firstErr = err
			}

			continue
		}
		result.Executed++
	}

	return result, firstErr
}

func validateRule(in RuleInput) (models.AutomationRule, error) {
	var rule models.AutomationRule

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return rule, web.Errorf(http.StatusUnprocessableEntity, "Nama rule wajib diisi maksimal 100 karakter.")
	}
	rule.Name = name

	eventType := strings.TrimSpace(in.EventType)
	if len(eventType) > 100 || !notificationTypePattern.MatchString(eventType) {
		return rule, web.Errorf(http.StatusUnprocessableEntity, "Tipe event tidak valid.")
	}
	rule.EventType = eventType

	if len(in.Conditions) > 10 {
		return rule, web.Errorf(http.StatusUnprocessableEntity, "Kondisi maksimal 10.")
	}
	conditions := make([]models.RuleCondition, 0, len(in.Conditions))
	for _, condition := range in.Conditions {
		field := strings.TrimSpace(condition.Field)
		if len(field) > 60 || !integrationKeyPattern.MatchString(field) {
			return rule, web.Errorf(http.StatusUnprocessableEntity, "Field kondisi tidak valid.")
		}
		operator := strings.TrimSpace(condition.Operator)
		switch operator {
		case "equals", "not_equals", "exists":
		default:
			return rule, web.Errorf(http.StatusUnprocessableEntity, "Operator kondisi tidak valid.")
		}
		value := strings.TrimSpace(condition.Value)
		if len(value) > 500 {
			return rule, web.Errorf(http.StatusUnprocessableEntity, "Nilai kondisi maksimal 500 karakter.")
		}
		conditions = append(conditions, models.RuleCondition{Field: field, Operator: operator, Value: value})
	}

	if len(in.Actions) == 0 || len(in.Actions) > 10 {
		return rule, web.Errorf(http.StatusUnprocessableEntity, "Aksi harus 1 sampai 10.")
	}
	actions := make([]models.RuleAction, 0, len(in.Actions))
	for _, action := range in.Actions {
		switch strings.TrimSpace(action.Type) {
		case "audit":
			key := strings.TrimSpace(action.Action)
			if len(key) > 120 || !notificationTypePattern.MatchString(key) {
				return rule, web.Errorf(http.StatusUnprocessableEntity, "Aksi audit tidak valid.")
			}
			actions = append(actions, models.RuleAction{Type: "audit", Action: key})
		case "notify":
			userIDs := uniqueIDs(action.UserIDs)
			if len(userIDs) == 0 || len(userIDs) > 50 {
				return rule, web.Errorf(http.StatusUnprocessableEntity, "Penerima notifikasi harus 1 sampai 50 user.")
			}
			title := strings.TrimSpace(action.Title)
			if title == "" || len(title) > 150 {
				return rule, web.Errorf(http.StatusUnprocessableEntity, "Judul notifikasi wajib diisi maksimal 150 karakter.")
			}
			body := strings.TrimSpace(action.Body)
			if body == "" || len(body) > 1000 {
				return rule, web.Errorf(http.StatusUnprocessableEntity, "Isi notifikasi wajib diisi maksimal 1000 karakter.")
			}
			actions = append(actions, models.RuleAction{Type: "notify", UserIDs: userIDs, Title: title, Body: body})
		default:
			return rule, web.Errorf(http.StatusUnprocessableEntity, "Tipe aksi tidak valid.")
		}
	}

	rule.Conditions = db.NewJSON(conditions)
	rule.Actions = db.NewJSON(actions)

	encoded, err := json.Marshal([]any{conditions, actions})
	if err != nil {
		return rule, err
	}
	if len(encoded) > 16<<10 {
		return rule, web.Errorf(http.StatusUnprocessableEntity, "Konfigurasi rule terlalu besar.")
	}

	return rule, nil
}

func ruleRow(ctx context.Context, schoolID, ruleID int64) (*models.AutomationRule, error) {
	rule, err := model.Query[models.AutomationRule]().
		WhereEq("id", ruleID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Rule tidak ditemukan.")
		}

		return nil, err
	}

	return &rule, nil
}

func conditionsMatch(conditions []models.RuleCondition, payload map[string]any) bool {
	for _, condition := range conditions {
		value := payloadString(payload[condition.Field])
		switch condition.Operator {
		case "exists":
			if value == "" {
				return false
			}
		case "equals":
			if value != condition.Value {
				return false
			}
		case "not_equals":
			if value == condition.Value {
				return false
			}
		}
	}

	return true
}

func payloadString(value any) string {
	if value == nil {
		return ""
	}

	return fmt.Sprint(value)
}

func runRuleActions(ctx context.Context, rule *models.AutomationRule, event AutomationEvent) error {
	for _, action := range rule.Actions.V {
		switch action.Type {
		case "audit":
			if _, err := platform.RecordAudit(ctx, platform.AuditEntry{
				Action:     action.Action,
				EntityType: "automation_rule",
				EntityID:   strconv.FormatInt(rule.ID, 10),
				After:      event.Payload,
				Source:     platform.AuditSourceSystem,
			}); err != nil {
				return err
			}
		case "notify":
			if _, err := Notify(ctx, NotificationInput{
				UserIDs: action.UserIDs,
				Type:    "automation.rule_triggered",
				Title:   action.Title,
				Body:    action.Body,
				Data:    event.Payload,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}
