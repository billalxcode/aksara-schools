package communication_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	identityfactories "app/modules/identity/database/factories"
	"app/modules/platform"
	platformfactories "app/modules/platform/database/factories"
	platformmodels "app/modules/platform/models"
	testkit "app/tests"
)

func schoolMember(t *testing.T, client *laraveltest.Client, school platformmodels.School) appmodels.User {
	t.Helper()

	user := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", school).For("user", user))

	return user
}

func userContext(client *laraveltest.Client, school platformmodels.School, user appmodels.User) context.Context {
	return auth.WithUser(platform.WithSchool(client.Context(), &school), &user)
}

func TestCreateDirectConversation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}

	if conversation.Type != communicationmodels.ConversationTypeDirect || conversation.Title != nil {
		t.Fatalf("conversation = %+v, want a direct conversation without a title", conversation)
	}
	if conversation.CreatedBy == nil || *conversation.CreatedBy != creator.ID {
		t.Fatalf("created by = %v, want %d", conversation.CreatedBy, creator.ID)
	}

	members, err := model.Query[communicationmodels.ConversationMember]().
		WhereEq("conversation_id", conversation.ID).
		Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if members != 2 {
		t.Fatalf("members = %d, want the creator and the other user", members)
	}
}

func TestCreateGroupConversation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	first := schoolMember(t, client, school)
	second := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{
		Type:      communicationmodels.ConversationTypeGroup,
		Title:     "  Kelas 10A  ",
		MemberIDs: []int64{first.ID, second.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	if conversation.Title == nil || *conversation.Title != "Kelas 10A" {
		t.Fatalf("title = %v, want it trimmed", conversation.Title)
	}
}

func TestCreateDirectRequiresTwoMembers(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	first := schoolMember(t, client, school)
	second := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	if _, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{first.ID, second.ID}}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCreateGroupRequiresTitle(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	if _, err := communication.CreateConversation(ctx, communication.ConversationInput{
		Type:      communicationmodels.ConversationTypeGroup,
		MemberIDs: []int64{other.ID},
	}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCreateRejectsOtherSchoolMember(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	creator := schoolMember(t, client, schoolA)
	outsider := schoolMember(t, client, schoolB)
	ctx := userContext(client, schoolA, creator)

	if _, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{outsider.ID}}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestCreateRejectsUnknownType(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	if _, err := communication.CreateConversation(ctx, communication.ConversationInput{
		Type:      "broadcast",
		MemberIDs: []int64{other.ID},
	}); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSendMessage(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}

	message, err := communication.SendMessage(ctx, conversation.ID, "  Halo  ", nil)
	if err != nil {
		t.Fatal(err)
	}

	if message.Body != "Halo" {
		t.Fatalf("body = %q, want it trimmed", message.Body)
	}
	if message.SenderID == nil || *message.SenderID != creator.ID {
		t.Fatalf("sender = %v, want %d", message.SenderID, creator.ID)
	}

	stored, err := model.Query[communicationmodels.Conversation]().WhereEq("id", conversation.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.LastMessageAt == nil {
		t.Fatal("last_message_at is empty")
	}
}

func TestSendReply(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}
	first, err := communication.SendMessage(ctx, conversation.ID, "Pertanyaan", nil)
	if err != nil {
		t.Fatal(err)
	}

	reply, err := communication.SendMessage(ctx, conversation.ID, "Jawaban", &first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reply.ReplyToID == nil || *reply.ReplyToID != first.ID {
		t.Fatalf("reply to = %v, want %d", reply.ReplyToID, first.ID)
	}
}

func TestSendReplyFromAnotherConversation(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	first, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}

	foreign, err := communication.SendMessage(ctx, second.ID, "Di percakapan lain", nil)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := communication.SendMessage(ctx, first.ID, "Balasan", &foreign.ID); !isStatus(err, 422) {
		t.Fatalf("error = %v, want 422", err)
	}
}

func TestSendRejectsEmptyAndLongBody(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := communication.SendMessage(ctx, conversation.ID, "   ", nil); !isStatus(err, 422) {
		t.Fatalf("empty body error = %v, want 422", err)
	}

	long := make([]byte, 5001)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := communication.SendMessage(ctx, conversation.ID, string(long), nil); !isStatus(err, 422) {
		t.Fatalf("long body error = %v, want 422", err)
	}
}

func TestNonMemberCannotSend(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	outsider := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := communication.SendMessage(userContext(client, school, outsider), conversation.ID, "Halo", nil); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestAnotherSchoolCannotRead(t *testing.T) {
	client := testkit.New(t)
	schoolA := client.Create(platformfactories.School)
	schoolB := client.Create(platformfactories.School)
	creator := schoolMember(t, client, schoolA)
	other := schoolMember(t, client, schoolA)
	outsider := schoolMember(t, client, schoolB)
	ctx := userContext(client, schoolA, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := communication.Messages(userContext(client, schoolB, outsider), conversation.ID, 10); !isStatus(err, 404) {
		t.Fatalf("error = %v, want 404", err)
	}
}

func TestMessagesListsNewestFirst(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}})
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"pertama", "kedua"} {
		if _, err := communication.SendMessage(ctx, conversation.ID, body, nil); err != nil {
			t.Fatal(err)
		}
	}

	messages, err := communication.Messages(ctx, conversation.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 || messages[0].Body != "kedua" {
		t.Fatalf("messages = %+v, want the newest one", messages)
	}
}

func TestConversationsListsOnlyMembership(t *testing.T) {
	client := testkit.New(t)
	school := client.Create(platformfactories.School)
	creator := schoolMember(t, client, school)
	other := schoolMember(t, client, school)
	outsider := schoolMember(t, client, school)
	ctx := userContext(client, school, creator)

	if _, err := communication.CreateConversation(ctx, communication.ConversationInput{MemberIDs: []int64{other.ID}}); err != nil {
		t.Fatal(err)
	}

	mine, err := communication.Conversations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(mine) != 1 {
		t.Fatalf("my conversations = %d, want 1", len(mine))
	}

	theirs, err := communication.Conversations(userContext(client, school, outsider))
	if err != nil {
		t.Fatal(err)
	}
	if len(theirs) != 0 {
		t.Fatalf("outsider conversations = %d, want 0", len(theirs))
	}
}

func isStatus(err error, status int) bool {
	var webErr *web.Error
	if !errors.As(err, &webErr) {
		return false
	}

	return webErr.Status == status
}
