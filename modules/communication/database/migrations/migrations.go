package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_001300_communication_create_conversations_table", Run: createConversationsTable},
	{Name: "2026_12_13_001310_communication_create_conversation_members_table", Run: createConversationMembersTable},
	{Name: "2026_12_13_001320_communication_create_messages_table", Run: createMessagesTable},
}
