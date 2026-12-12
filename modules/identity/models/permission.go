package models

import "time"

// Permission is one capability a role may grant, identified by a stable key.
type Permission struct {
	ID          int64     `json:"id"`
	Key         string    `json:"key"`
	Area        string    `json:"area"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
