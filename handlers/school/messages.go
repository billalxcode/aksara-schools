package school

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
)

type messageIndexQuery struct {
	ConversationID int64 `json:"conversation_id"`
}

// ConversationForm creates a conversation.
type ConversationForm struct {
	Type      string  `json:"type"`
	Title     string  `json:"title"`
	MemberIDs []int64 `json:"member_ids"`
}

// Rules validates the conversation body.
func (f *ConversationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In("direct", "group")),
		rule.Field(&f.Title, rule.Max(100)),
	)
}

// MessageForm sends a message.
type MessageForm struct {
	Body string `json:"body"`
}

// Rules validates the message body.
func (f *MessageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
	)
}

// MessagesPage renders the conversation list and one thread.
func MessagesPage(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}
	me := appmodels.CurrentUser(r)

	var params messageIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	conversations, err := communication.Conversations(r)
	if err != nil {
		return web.Fail(err)
	}
	selected := params.ConversationID
	if selected == 0 && len(conversations) > 0 {
		selected = conversations[0].ID
	}

	conversationProps := make([]inertia.Props, 0, len(conversations))
	for _, conversation := range conversations {
		item := inertia.Props{"id": conversation.ID, "type": conversation.Type}
		if conversation.Title != nil {
			item["title"] = *conversation.Title
		}
		if conversation.LastMessageAt != nil {
			item["lastMessageAt"] = conversation.LastMessageAt.Format("2006-01-02T15:04:05Z07:00")
		}
		conversationProps = append(conversationProps, item)
	}

	var selectedConversation inertia.Props
	var thread []inertia.Props
	if selected != 0 {
		conversation, err := model.Query[communicationmodels.Conversation]().
			WhereEq("id", selected).
			WhereEq("school_id", school.ID).
			First(r)
		if err != nil {
			return web.Fail(err)
		}

		memberRows, err := model.Query[communicationmodels.ConversationMember]().
			WhereEq("conversation_id", conversation.ID).
			With("user").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		members := make([]inertia.Props, 0, len(memberRows))
		for _, member := range memberRows {
			item := inertia.Props{"id": member.UserID}
			if member.User != nil {
				item["name"] = member.User.Name
			}
			members = append(members, item)
		}

		selectedConversation = inertia.Props{"id": conversation.ID, "type": conversation.Type, "members": members, "memberCount": len(members)}
		if conversation.Title != nil {
			selectedConversation["title"] = *conversation.Title
		}

		messages, err := communication.Messages(r, conversation.ID, 50)
		if err != nil {
			return web.Fail(err)
		}

		senderIDs := make([]int64, 0, len(messages))
		for _, message := range messages {
			if message.SenderID != nil {
				senderIDs = append(senderIDs, *message.SenderID)
			}
		}
		senderNames := map[int64]string{}
		if len(senderIDs) > 0 {
			senders, err := model.Query[appmodels.User]().WhereIn("id", senderIDs).Get(r)
			if err != nil {
				return web.Fail(err)
			}
			for _, sender := range senders {
				senderNames[sender.ID] = sender.Name
			}
		}

		thread = make([]inertia.Props, 0, len(messages))
		for i := len(messages) - 1; i >= 0; i-- {
			message := messages[i]
			item := inertia.Props{
				"id":        message.ID,
				"body":      message.Body,
				"createdAt": message.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				"mine":      message.SenderID != nil && me != nil && *message.SenderID == me.ID,
			}
			if message.SenderID != nil {
				item["sender"] = senderNames[*message.SenderID]
			}
			thread = append(thread, item)
		}
	}

	memberships, err := model.Query[identitymodels.SchoolMembership]().
		WhereEq("school_id", school.ID).
		WhereEq("status", identitymodels.MembershipStatusActive).
		With("user").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	members := make([]inertia.Props, 0, len(memberships))
	for _, membership := range memberships {
		if membership.User == nil {
			continue
		}
		members = append(members, inertia.Props{"id": membership.UserID, "name": membership.User.Name})
	}

	return inertia.Render("School/Admin/Communication/Messages/Index", inertia.Props{
		"conversations": conversationProps,
		"conversation":  selectedConversation,
		"thread":        thread,
		"members":       members,
		"filters":       inertia.Props{"conversationId": selected},
	})
}

// StoreConversation creates a conversation.
func StoreConversation(r *web.Request) *web.Response {
	form, err := r.Validate[ConversationForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.MemberIDs) == 0 {
		return fieldError("member_ids", "Pilih minimal satu anggota.")
	}

	conversation, err := communication.CreateConversation(r, communication.ConversationInput{
		Type:      communicationmodels.ConversationType(form.Type),
		Title:     form.Title,
		MemberIDs: form.MemberIDs,
	})
	if err != nil {
		if isUnprocessable(err) {
			return fieldError("member_ids", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.RedirectRoute("school.messages.index", "conversation_id", conversation.ID).With("status", "Percakapan dibuat.")
}

// SendMessage posts a message to a conversation.
func SendMessage(r *web.Request) *web.Response {
	conversationID, err := strconv.ParseInt(r.PathValue("conversation"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[MessageForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := communication.SendMessage(r, conversationID, form.Body, nil); err != nil {
		if isUnprocessable(err) {
			return fieldError("body", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pesan terkirim.")
}
