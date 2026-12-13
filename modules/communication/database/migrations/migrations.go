package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_14_005400_communication_create_parent_teacher_meetings_table", Run: createParentTeacherMeetingsTable},
	{Name: "2026_12_14_005300_communication_create_school_events_table", Run: createSchoolEventsTable},
	{Name: "2026_12_14_005310_communication_create_event_registrations_table", Run: createEventRegistrationsTable},
	{Name: "2026_12_13_001300_communication_create_conversations_table", Run: createConversationsTable},
	{Name: "2026_12_13_001310_communication_create_conversation_members_table", Run: createConversationMembersTable},
	{Name: "2026_12_13_001320_communication_create_messages_table", Run: createMessagesTable},
	{Name: "2026_12_13_001400_communication_create_announcements_table", Run: createAnnouncementsTable},
	{Name: "2026_12_13_001410_communication_create_announcement_recipients_table", Run: createAnnouncementRecipientsTable},
}
