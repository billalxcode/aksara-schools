package models

import (
	"time"

	"go.laravel.com/db"

	platformmodels "app/modules/platform/models"
)

// RuleCondition compares one top-level event payload field.
type RuleCondition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

// RuleAction is one closed operation a rule runs.
type RuleAction struct {
	Type    string  `json:"type"`
	Action  string  `json:"action,omitempty"`
	UserIDs []int64 `json:"user_ids,omitempty"`
	Title   string  `json:"title,omitempty"`
	Body    string  `json:"body,omitempty"`
}

// AutomationRule reacts to one event type when its conditions match.
type AutomationRule struct {
	ID         int64                    `json:"id"`
	SchoolID   int64                    `json:"school_id"`
	Name       string                   `json:"name"`
	EventType  string                   `json:"event_type"`
	Conditions db.JSON[[]RuleCondition] `json:"conditions"`
	Actions    db.JSON[[]RuleAction]    `json:"actions"`
	IsEnabled  bool                     `json:"is_enabled"`
	CreatedAt  time.Time                `json:"created_at"`
	UpdatedAt  time.Time                `json:"updated_at"`

	School *platformmodels.School `json:"school,omitzero" model:"belongs_to"`
}
