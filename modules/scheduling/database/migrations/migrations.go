package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_003600_scheduling_create_timetable_periods_table", Run: createTimetablePeriodsTable},
	{Name: "2026_12_13_003610_scheduling_create_schedules_table", Run: createSchedulesTable},
	{Name: "2026_12_14_003700_scheduling_create_substitute_assignments_table", Run: createSubstituteAssignmentsTable},
	{Name: "2026_12_14_003800_scheduling_create_attendance_records_table", Run: createAttendanceRecordsTable},
	{Name: "2026_12_14_003900_scheduling_create_employee_attendances_table", Run: createEmployeeAttendancesTable},
	{Name: "2026_12_14_004000_scheduling_create_leave_types_table", Run: createLeaveTypesTable},
	{Name: "2026_12_14_004010_scheduling_create_leave_requests_table", Run: createLeaveRequestsTable},
}
