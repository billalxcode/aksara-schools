package models

import "time"

// DeliveryStatus is the state of one channel's delivery.
type DeliveryStatus string

const (
	DeliveryStatusQueued DeliveryStatus = "queued"
	DeliveryStatusSent   DeliveryStatus = "sent"
	DeliveryStatusFailed DeliveryStatus = "failed"
)

// NotificationDelivery is one channel attempt for a notification.
type NotificationDelivery struct {
	ID             int64          `json:"id"`
	NotificationID int64          `json:"notification_id"`
	Channel        Channel        `json:"channel"`
	Status         DeliveryStatus `json:"status" db:",default"`
	Error          *string        `json:"error"`
	SentAt         *time.Time     `json:"sent_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`

	Notification *Notification `json:"notification,omitzero" model:"belongs_to"`
}
