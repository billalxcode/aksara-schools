package communication

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	appmodels "app/models"
	"app/modules/communication/models"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
)

// PermissionAnnouncementsManage guards creating and publishing announcements.
const PermissionAnnouncementsManage = "communication.announcements.manage"

// AnnouncementInput describes a draft announcement with explicit recipients.
type AnnouncementInput struct {
	Title        string
	Body         string
	RecipientIDs []int64
	Pinned       bool
	Urgent       bool
}

// CreateAnnouncement stores a draft for the school in ctx with a recipient
// snapshot.
func CreateAnnouncement(ctx context.Context, in AnnouncementInput) (*models.Announcement, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 150 karakter.")
	}
	body := strings.TrimSpace(in.Body)
	if body == "" || len(body) > 10000 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Isi wajib diisi maksimal 10000 karakter.")
	}

	recipients := uniqueIDs(in.RecipientIDs)
	if len(recipients) == 0 || len(recipients) > 500 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Penerima harus 1 sampai 500 user.")
	}

	count, err := model.Query[identitymodels.SchoolMembership]().
		WhereEq("school_id", schoolID).
		WhereEq("status", identitymodels.MembershipStatusActive).
		WhereIn("user_id", recipients).
		Count(ctx)
	if err != nil {
		return nil, err
	}
	if count != len(recipients) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Sebagian penerima bukan anggota aktif sekolah ini.")
	}

	var announcement *models.Announcement
	err = db.Transaction(ctx, func(ctx context.Context) error {
		announcement = &models.Announcement{
			SchoolID: schoolID,
			AuthorID: &me.ID,
			Title:    title,
			Body:     body,
			Status:   models.AnnouncementStatusDraft,
			Pinned:   in.Pinned,
			Urgent:   in.Urgent,
		}
		if err := model.Create(ctx, announcement); err != nil {
			return err
		}

		for _, userID := range recipients {
			recipient := &models.AnnouncementRecipient{
				AnnouncementID: announcement.ID,
				UserID:         userID,
			}
			if err := model.Create(ctx, recipient); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return announcement, nil
}

// PublishAnnouncement makes a draft visible to its recipients, optionally
// until expiresAt.
func PublishAnnouncement(ctx context.Context, announcementID int64, expiresAt *time.Time) (*models.Announcement, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	announcement, err := findAnnouncement(ctx, schoolID, announcementID)
	if err != nil {
		return nil, err
	}
	if announcement.Status != models.AnnouncementStatusDraft {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Pengumuman sudah diterbitkan.")
	}

	var expires *time.Time
	if expiresAt != nil {
		value := expiresAt.UTC()
		if !value.After(date.Now(ctx)) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Tanggal kedaluwarsa harus di masa depan.")
		}
		expires = &value
	}

	now := date.Now(ctx).UTC()
	if err := model.Update(ctx, &announcement, db.Values{
		"status":       models.AnnouncementStatusPublished,
		"published_at": now,
		"expires_at":   expires,
	}); err != nil {
		return nil, err
	}

	return &announcement, nil
}

// Announcements lists the published, unexpired announcements the current user
// received, pinned first.
func Announcements(ctx context.Context) ([]models.Announcement, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	recipients, err := model.Query[models.AnnouncementRecipient]().WhereEq("user_id", me.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(recipients) == 0 {
		return []models.Announcement{}, nil
	}

	ids := make([]int64, len(recipients))
	for i, recipient := range recipients {
		ids[i] = recipient.AnnouncementID
	}

	return model.Query[models.Announcement]().
		WhereEq("school_id", schoolID).
		WhereEq("status", models.AnnouncementStatusPublished).
		WhereIn("id", ids).
		WhereRaw("(expires_at IS NULL OR expires_at > ?)", date.Now(ctx).UTC()).
		OrderByDesc("pinned").
		OrderByDesc("published_at").
		OrderByDesc("id").
		Get(ctx)
}

// MarkAnnouncementRead marks the current user's copy of an announcement read.
func MarkAnnouncementRead(ctx context.Context, announcementID int64) (*models.AnnouncementRecipient, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}
	me := appmodels.CurrentUser(ctx)
	if me == nil {
		return nil, web.Errorf(http.StatusUnauthorized, "Silakan masuk terlebih dahulu.")
	}

	if _, err := findAnnouncement(ctx, schoolID, announcementID); err != nil {
		return nil, err
	}

	recipient, err := model.Query[models.AnnouncementRecipient]().
		WhereEq("announcement_id", announcementID).
		WhereEq("user_id", me.ID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Pengumuman tidak ditemukan.")
		}

		return nil, err
	}

	if recipient.ReadAt == nil {
		if err := model.Update(ctx, &recipient, db.Values{"read_at": date.Now(ctx).UTC()}); err != nil {
			return nil, err
		}
	}

	return &recipient, nil
}

func findAnnouncement(ctx context.Context, schoolID, id int64) (models.Announcement, error) {
	announcement, err := model.Query[models.Announcement]().
		WhereEq("id", id).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return announcement, web.Errorf(http.StatusNotFound, "Pengumuman tidak ditemukan.")
		}

		return announcement, err
	}

	return announcement, nil
}
