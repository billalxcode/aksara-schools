package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	corefactories "app/database/factories"
	appmodels "app/models"
	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	identityfactories "app/modules/identity/database/factories"
	"app/modules/platform"
	testkit "app/tests"
)

func TestMessagePageRequiresAuth(t *testing.T) {
	client := testkit.New(t)
	newTenant(t, client, "demo.example.com")

	client.WithoutRedirects().
		Get("https://demo.example.com/school/messages").
		AssertRedirect("/login")
}

func TestMessageIndexRenders(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")

	client.ActingAs(&tenant.user).
		Get("https://demo.example.com/school/messages").
		AssertOK().
		AssertInertia("School/Admin/Communication/Messages/Index")
}

func TestConversationCanBeCreatedAndMessageSent(t *testing.T) {
	client := testkit.New(t)
	tenant := newTenant(t, client, "demo.example.com")
	other := messageMember(t, client, tenant)

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/messages", url.Values{
			"type":         {"direct"},
			"member_ids[]": {itoa(other.ID)},
		}).
		AssertOK()

	ctx := platform.WithSchool(client.Context(), &tenant.school)
	conversation, err := model.Query[communicationmodels.Conversation]().WhereEq("school_id", tenant.school.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&tenant.user).
		Post("https://demo.example.com/school/messages/"+itoa(conversation.ID)+"/send", url.Values{
			"body": {"Halo, ada waktu?"},
		}).
		AssertOK()

	message, err := model.Query[communicationmodels.Message]().WhereEq("conversation_id", conversation.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if message.Body != "Halo, ada waktu?" {
		t.Fatalf("body = %q, want the sent message", message.Body)
	}
}

func TestMessageIsTenantIsolated(t *testing.T) {
	client := testkit.New(t)
	first := newTenant(t, client, "satu.example.com")
	newTenant(t, client, "dua.example.com")
	other := messageMember(t, client, first)
	ctx := auth.WithUser(platform.WithSchool(client.Context(), &first.school), &first.user)

	conversation, err := communication.CreateConversation(ctx, communication.ConversationInput{
		Type: communicationmodels.ConversationTypeDirect, MemberIDs: []int64{other.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first.user).
		Post("https://dua.example.com/school/messages/"+itoa(conversation.ID)+"/send", url.Values{"body": {"halo"}}).
		AssertForbidden()
}

func messageMember(t *testing.T, client *laraveltest.Client, tenantRow tenant) appmodels.User {
	t.Helper()

	user := client.Create(corefactories.User)
	client.Create(identityfactories.SchoolMembership.For("school", tenantRow.school).For("user", user))

	return user
}
