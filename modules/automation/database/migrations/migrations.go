package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_001200_automation_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_12_13_001210_automation_create_notification_deliveries_table", Run: createNotificationDeliveriesTable},
}
