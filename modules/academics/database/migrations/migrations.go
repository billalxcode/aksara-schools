package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_001600_academics_create_calendar_events_table", Run: createCalendarEventsTable},
}
