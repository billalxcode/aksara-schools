package automation_test

import (
	"context"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	"app/modules/automation"
	automationmodels "app/modules/automation/models"
	"app/modules/identity"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	"app/policies"
	testkit "app/tests"
)

func TestCreateRule(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	rule, err := automation.CreateRule(ctx, automation.RuleInput{
		Name:      "  Notify paid  ",
		EventType: "invoice.paid",
		Conditions: []automationmodels.RuleCondition{
			{Field: "status", Operator: "equals", Value: "paid"},
		},
		Actions: []automationmodels.RuleAction{
			{Type: "audit", Action: "billing.invoice_paid"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if rule.Name != "Notify paid" || rule.EventType != "invoice.paid" {
		t.Fatalf("rule = %+v, want trimmed name and event type", rule)
	}
	if !rule.IsEnabled {
		t.Fatal("a new rule is disabled")
	}
	if len(rule.Conditions.V) != 1 || rule.Conditions.V[0].Field != "status" {
		t.Fatalf("conditions = %+v, want the stored condition", rule.Conditions.V)
	}
	if len(rule.Actions.V) != 1 || rule.Actions.V[0].Action != "billing.invoice_paid" {
		t.Fatalf("actions = %+v, want the stored action", rule.Actions.V)
	}
}

func TestCreateRuleValidates(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	valid := automation.RuleInput{
		Name:      "Rule",
		EventType: "invoice.paid",
		Actions:   []automationmodels.RuleAction{{Type: "audit", Action: "billing.invoice_paid"}},
	}

	manyConditions := make([]automationmodels.RuleCondition, 11)
	for i := range manyConditions {
		manyConditions[i] = automationmodels.RuleCondition{Field: "status", Operator: "equals", Value: "paid"}
	}

	cases := map[string]func(*automation.RuleInput){
		"empty name":          func(in *automation.RuleInput) { in.Name = " " },
		"invalid event":       func(in *automation.RuleInput) { in.EventType = "Invoice" },
		"too many conditions": func(in *automation.RuleInput) { in.Conditions = manyConditions },
		"invalid field": func(in *automation.RuleInput) {
			in.Conditions = []automationmodels.RuleCondition{{Field: "Bad Field", Operator: "equals"}}
		},
		"invalid operator": func(in *automation.RuleInput) {
			in.Conditions = []automationmodels.RuleCondition{{Field: "status", Operator: "like"}}
		},
		"no actions":     func(in *automation.RuleInput) { in.Actions = nil },
		"invalid action": func(in *automation.RuleInput) { in.Actions = []automationmodels.RuleAction{{Type: "webhook"}} },
		"invalid audit": func(in *automation.RuleInput) {
			in.Actions = []automationmodels.RuleAction{{Type: "audit", Action: "Audit"}}
		},
		"notify no users": func(in *automation.RuleInput) {
			in.Actions = []automationmodels.RuleAction{{Type: "notify", Title: "T", Body: "B"}}
		},
		"notify no title": func(in *automation.RuleInput) {
			in.Actions = []automationmodels.RuleAction{{Type: "notify", UserIDs: []int64{1}, Body: "B"}}
		},
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := valid
			change(&in)

			if _, err := automation.CreateRule(ctx, in); err == nil {
				t.Fatal("CreateRule() accepted invalid input")
			}
		})
	}
}

func TestUpdateAndDeleteRule(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	rule, err := automation.CreateRule(ctx, automation.RuleInput{
		Name: "Rule", EventType: "invoice.paid",
		Actions: []automationmodels.RuleAction{{Type: "audit", Action: "billing.invoice_paid"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	disabled := false
	updated, err := automation.UpdateRule(ctx, rule.ID, automation.RuleInput{
		Name: "Rule baru", EventType: "invoice.overdue",
		Actions: []automationmodels.RuleAction{{Type: "audit", Action: "billing.invoice_overdue"}},
		Enabled: &disabled,
	})
	if err != nil {
		t.Fatal(err)
	}

	stored, err := model.Query[automationmodels.AutomationRule]().WhereEq("id", updated.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Rule baru" || stored.EventType != "invoice.overdue" || stored.IsEnabled {
		t.Fatalf("stored = %+v, want the updated, disabled rule", stored)
	}

	if err := automation.DeleteRule(ctx, rule.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[automationmodels.AutomationRule]().WhereEq("id", rule.ID).First(ctx); err == nil {
		t.Fatal("the rule still exists")
	}
}

func TestRuleIsSchoolScoped(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	ctxA := platform.WithSchool(client.Context(), &schoolA)
	ctxB := platform.WithSchool(client.Context(), &schoolB)

	rule, err := automation.CreateRule(ctxA, automation.RuleInput{
		Name: "Rule", EventType: "invoice.paid",
		Actions: []automationmodels.RuleAction{{Type: "audit", Action: "billing.invoice_paid"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := automation.UpdateRule(ctxB, rule.ID, automation.RuleInput{Name: "Curang", EventType: "invoice.paid"}); !isErrorStatus(err, 404) {
		t.Fatalf("cross-school update error = %v, want 404", err)
	}

	rules, err := automation.Rules(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 0 {
		t.Fatalf("rules = %+v, want none for school B", rules)
	}
}

func TestDispatchMatchesConditions(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	createRule(t, ctx, []automationmodels.RuleCondition{
		{Field: "status", Operator: "equals", Value: "paid"},
		{Field: "note", Operator: "exists"},
		{Field: "type", Operator: "not_equals", Value: "draft"},
	})

	result, err := automation.DispatchEvent(ctx, automation.AutomationEvent{
		Type:    "invoice.paid",
		Payload: map[string]any{"status": "paid", "note": "lunas", "type": "final"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Matched != 1 || result.Executed != 1 || result.Skipped != 0 {
		t.Fatalf("result = %+v, want one matched and executed rule", result)
	}

	result, err = automation.DispatchEvent(ctx, automation.AutomationEvent{
		Type:    "invoice.paid",
		Payload: map[string]any{"status": "unpaid", "note": "x", "type": "final"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Matched != 0 || result.Skipped != 1 {
		t.Fatalf("result = %+v, want the condition to skip the rule", result)
	}
}

func TestDispatchRunsAuditAction(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	createRule(t, ctx, nil)

	if _, err := automation.DispatchEvent(ctx, automation.AutomationEvent{Type: "invoice.paid"}); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[platformmodels.AuditLog]().WhereEq("action", "billing.invoice_paid").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("audit rows = %d, want 1", count)
	}
}

func TestDispatchRunsNotifyAction(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	user := client.Create(corefactories.User)

	_, err := automation.CreateRule(ctx, automation.RuleInput{
		Name:      "Notify",
		EventType: "invoice.paid",
		Actions: []automationmodels.RuleAction{
			{Type: "notify", UserIDs: []int64{user.ID}, Title: "Invoice lunas", Body: "Pembayaran diterima."},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := automation.DispatchEvent(ctx, automation.AutomationEvent{Type: "invoice.paid"}); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[automationmodels.Notification]().WhereEq("user_id", user.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("notifications = %d, want 1", count)
	}
}

func TestDispatchSkipsDisabledRule(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)
	disabled := false

	_, err := automation.CreateRule(ctx, automation.RuleInput{
		Name: "Disabled", EventType: "invoice.paid",
		Actions: []automationmodels.RuleAction{{Type: "audit", Action: "billing.invoice_paid"}},
		Enabled: &disabled,
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := automation.DispatchEvent(ctx, automation.AutomationEvent{Type: "invoice.paid"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Matched != 0 || result.Executed != 0 {
		t.Fatalf("result = %+v, want the disabled rule ignored", result)
	}
}

func TestDispatchReportsActionFailure(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	ctx := platform.WithSchool(client.Context(), &school)

	_, err := automation.CreateRule(ctx, automation.RuleInput{
		Name: "Broken", EventType: "invoice.paid",
		Actions: []automationmodels.RuleAction{
			{Type: "notify", UserIDs: []int64{999999}, Title: "T", Body: "B"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := automation.DispatchEvent(ctx, automation.AutomationEvent{Type: "invoice.paid"})
	if err == nil {
		t.Fatal("DispatchEvent() hid the action error")
	}
	if result.Failed != 1 || result.Executed != 0 {
		t.Fatalf("result = %+v, want one failed rule", result)
	}
}

func TestManageAutomationPolicy(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	other := client.Create(platformfactories.School)

	membership := schoolMember(t, client, school)
	grantPermission(t, client, school, &membership, automation.PermissionRulesManage)
	user := userOf(t, client, membership.UserID)
	ctx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &membership), &user)

	if allowed, err := auth.Can(ctx, policies.ManageAutomation(&school)); err != nil || !allowed {
		t.Fatalf("Can() = (%v, %v), want (true, nil)", allowed, err)
	}
	if allowed, err := auth.Can(ctx, policies.ManageAutomation(&other)); err != nil || allowed {
		t.Fatalf("Can() for another school = (%v, %v), want (false, nil)", allowed, err)
	}

	plain := schoolMember(t, client, school)
	plainUser := userOf(t, client, plain.UserID)
	plainCtx := auth.WithUser(identity.WithMembership(platform.WithSchool(client.Context(), &school), &plain), &plainUser)
	if allowed, err := auth.Can(plainCtx, policies.ManageAutomation(&school)); err != nil || allowed {
		t.Fatalf("Can() without the permission = (%v, %v), want (false, nil)", allowed, err)
	}
}

func createRule(t *testing.T, ctx context.Context, conditions []automationmodels.RuleCondition) {
	t.Helper()

	_, err := automation.CreateRule(ctx, automation.RuleInput{
		Name:       "Rule",
		EventType:  "invoice.paid",
		Conditions: conditions,
		Actions:    []automationmodels.RuleAction{{Type: "audit", Action: "billing.invoice_paid"}},
	})
	if err != nil {
		t.Fatal(err)
	}
}
