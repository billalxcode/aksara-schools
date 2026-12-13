package communication

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/communication/models"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
)

// ConversationInput describes a conversation to create. The current user is
// always a member.
type ConversationInput struct {
	Type      models.ConversationType
	Title     string
	MemberIDs []int64
}

// CreateConversation creates a direct or group conversation for active
// members of the school in ctx.
func CreateConversation(ctx context.Context, in ConversationInput) (*models.Conversation, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	conversationType := in.Type
	if conversationType == "" {
		conversationType = models.ConversationTypeDirect
	}
	if !conversationType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe percakapan tidak valid.")
	}

	memberIDs := uniqueIDs(append([]int64{me.ID}, in.MemberIDs...))
	switch conversationType {
	case models.ConversationTypeDirect:
		if len(memberIDs) != 2 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Percakapan langsung harus berisi dua anggota.")
		}
	case models.ConversationTypeGroup:
		if len(memberIDs) < 2 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Grup harus berisi minimal dua anggota.")
		}
	}

	title := strings.TrimSpace(in.Title)
	if conversationType == models.ConversationTypeGroup && title == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul grup wajib diisi.")
	}
	if len(title) > 100 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul maksimal 100 karakter.")
	}

	count, err := model.Query[identitymodels.SchoolMembership]().
		WhereEq("school_id", schoolID).
		WhereEq("status", identitymodels.MembershipStatusActive).
		WhereIn("user_id", memberIDs).
		Count(ctx)
	if err != nil {
		return nil, err
	}
	if count != len(memberIDs) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sebagian anggota bukan anggota aktif sekolah ini.")
	}

	var conversation *models.Conversation
	err = db.Transaction(ctx, func(ctx context.Context) error {
		var titlePtr *string
		if conversationType == models.ConversationTypeGroup {
			titlePtr = &title
		}

		conversation = &models.Conversation{
			SchoolID:  schoolID,
			Type:      conversationType,
			Title:     titlePtr,
			CreatedBy: &me.ID,
		}
		if err := model.Create(ctx, conversation); err != nil {
			return err
		}

		joined := date.Now(ctx).UTC()
		for _, userID := range memberIDs {
			member := &models.ConversationMember{
				ConversationID: conversation.ID,
				UserID:         userID,
				JoinedAt:       joined,
			}
			if err := model.Create(ctx, member); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return conversation, nil
}

// SendMessage appends a plain-text message from the current member.
func SendMessage(ctx context.Context, conversationID int64, body string, replyToID *int64) (*models.Message, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	conversation, err := findConversation(ctx, schoolID, conversationID)
	if err != nil {
		return nil, err
	}
	if _, err := requireMember(ctx, conversation.ID, me.ID); err != nil {
		return nil, err
	}

	body = strings.TrimSpace(body)
	if body == "" || len(body) > 5000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pesan wajib diisi maksimal 5000 karakter.")
	}

	if replyToID != nil {
		if _, err := model.Query[models.Message]().
			WhereEq("id", *replyToID).
			WhereEq("conversation_id", conversation.ID).
			First(ctx); err != nil {
			if db.IsNotFound(err) {
				return nil, web.Errorf(http.StatusUnprocessableEntity, "Pesan yang dibalas tidak ada pada percakapan ini.")
			}

			return nil, err
		}
	}

	message := &models.Message{
		ConversationID: conversation.ID,
		SenderID:       &me.ID,
		Body:           body,
		ReplyToID:      replyToID,
	}
	if err := model.Create(ctx, message); err != nil {
		return nil, err
	}

	if err := model.Update(ctx, &conversation, db.Values{"last_message_at": date.Now(ctx).UTC()}); err != nil {
		return nil, err
	}

	return message, nil
}

// Messages lists the newest messages of a conversation the current user belongs
// to.
func Messages(ctx context.Context, conversationID int64, limit int) ([]models.Message, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	conversation, err := findConversation(ctx, schoolID, conversationID)
	if err != nil {
		return nil, err
	}
	if _, err := requireMember(ctx, conversation.ID, me.ID); err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	return model.Query[models.Message]().
		WhereEq("conversation_id", conversation.ID).
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
}

// Conversations lists the current user's conversations in the school of ctx.
func Conversations(ctx context.Context) ([]models.Conversation, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	members, err := model.Query[models.ConversationMember]().WhereEq("user_id", me.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return []models.Conversation{}, nil
	}

	ids := make([]int64, len(members))
	for i, member := range members {
		ids[i] = member.ConversationID
	}

	return model.Query[models.Conversation]().
		WhereEq("school_id", schoolID).
		WhereIn("id", ids).
		OrderByDesc("id").
		Get(ctx)
}

func findConversation(ctx context.Context, schoolID, id int64) (models.Conversation, error) {
	conversation, err := model.Query[models.Conversation]().
		WhereEq("id", id).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return conversation, web.Errorf(http.StatusNotFound, "Percakapan tidak ditemukan.")
		}

		return conversation, err
	}

	return conversation, nil
}

func requireMember(ctx context.Context, conversationID, userID int64) (models.ConversationMember, error) {
	member, err := model.Query[models.ConversationMember]().
		WhereEq("conversation_id", conversationID).
		WhereEq("user_id", userID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return member, web.Errorf(http.StatusNotFound, "Percakapan tidak ditemukan.")
		}

		return member, err
	}

	return member, nil
}

func uniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}

	return unique
}
