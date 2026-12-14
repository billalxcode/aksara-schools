package school

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/communication"
	communicationmodels "app/modules/communication/models"
	identitymodels "app/modules/identity/models"
	"app/modules/platform"
)

type announcementIndexQuery struct {
	Status         string `json:"status"`
	AnnouncementID int64  `json:"announcement_id"`
	Page           int    `json:"page"`
}

// AnnouncementForm writes an announcement.
type AnnouncementForm struct {
	Title        string  `json:"title"`
	Body         string  `json:"body"`
	Pinned       bool    `json:"pinned"`
	Urgent       bool    `json:"urgent"`
	RecipientIDs []int64 `json:"recipient_ids"`
}

// Rules validates the announcement body.
func (f *AnnouncementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
	)
}

// Announcements renders the announcement list with one detail.
func Announcements(r *web.Request) *web.Response {
	school, ok := platform.SchoolFrom(r)
	if !ok {
		return platform.AbortTenant(r, http.StatusNotFound, "tenant_not_found", "Sekolah tidak ditemukan.")
	}

	var params announcementIndexQuery
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	perPage := 10
	page := params.Page
	if page < 1 {
		page = 1
	}

	query := model.Query[communicationmodels.Announcement]().WhereEq("school_id", school.ID)
	if params.Status != "" {
		query = query.WhereEq("status", params.Status)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := query.OrderByDesc("id").Limit(perPage).Offset((page - 1) * perPage).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lastPage := (total + perPage - 1) / perPage
	if lastPage < 1 {
		lastPage = 1
	}

	announcements := make([]inertia.Props, 0, len(rows))
	for _, announcement := range rows {
		item := inertia.Props{
			"id": announcement.ID, "title": announcement.Title, "status": announcement.Status,
			"pinned": announcement.Pinned, "urgent": announcement.Urgent,
		}
		if announcement.PublishedAt != nil {
			item["publishedAt"] = announcement.PublishedAt.Format("2006-01-02T15:04:05Z07:00")
		}
		announcements = append(announcements, item)
	}

	selectedID := params.AnnouncementID
	if selectedID == 0 && len(rows) > 0 {
		selectedID = rows[0].ID
	}

	var selected inertia.Props
	if selectedID != 0 {
		announcement, err := model.Query[communicationmodels.Announcement]().
			WhereEq("id", selectedID).
			WhereEq("school_id", school.ID).
			First(r)
		if err != nil {
			return web.Fail(err)
		}

		recipientRows, err := model.Query[communicationmodels.AnnouncementRecipient]().
			WhereEq("announcement_id", announcement.ID).
			With("user").
			OrderBy("id").
			Limit(100).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		recipients := make([]inertia.Props, 0, len(recipientRows))
		read := 0
		for _, recipient := range recipientRows {
			item := inertia.Props{"id": recipient.ID, "read": recipient.ReadAt != nil}
			if recipient.User != nil {
				item["name"] = recipient.User.Name
			}
			if recipient.ReadAt != nil {
				read++
				item["readAt"] = recipient.ReadAt.Format("2006-01-02T15:04:05Z07:00")
			}
			recipients = append(recipients, item)
		}

		selected = inertia.Props{
			"id": announcement.ID, "title": announcement.Title, "body": announcement.Body,
			"status": announcement.Status, "pinned": announcement.Pinned, "urgent": announcement.Urgent,
			"recipients":      recipients,
			"readCount":       read,
			"totalRecipients": len(recipients),
		}
		if announcement.PublishedAt != nil {
			selected["publishedAt"] = announcement.PublishedAt.Format("2006-01-02T15:04:05Z07:00")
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
		members = append(members, inertia.Props{"id": membership.UserID, "name": membership.User.Name, "email": membership.User.Email})
	}

	draft, err := model.Query[communicationmodels.Announcement]().WhereEq("school_id", school.ID).WhereEq("status", communicationmodels.AnnouncementStatusDraft).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	published, err := model.Query[communicationmodels.Announcement]().WhereEq("school_id", school.ID).WhereEq("status", communicationmodels.AnnouncementStatusPublished).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	archived, err := model.Query[communicationmodels.Announcement]().WhereEq("school_id", school.ID).WhereEq("status", communicationmodels.AnnouncementStatusArchived).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("School/Admin/Communication/Announcements/Index", inertia.Props{
		"announcements": announcements,
		"announcement":  selected,
		"members":       members,
		"filters":       inertia.Props{"status": params.Status, "announcementId": selectedID},
		"pagination": inertia.Props{
			"page": page, "perPage": perPage, "total": total, "lastPage": lastPage,
		},
		"stats": inertia.Props{"draft": draft, "published": published, "archived": archived},
	})
}

// StoreAnnouncement creates a draft.
func StoreAnnouncement(r *web.Request) *web.Response {
	form, err := r.Validate[AnnouncementForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.RecipientIDs) == 0 {
		return fieldError("recipient_ids", "Pilih minimal satu penerima.")
	}

	if _, err := communication.CreateAnnouncement(r, communication.AnnouncementInput{
		Title: form.Title, Body: form.Body, RecipientIDs: form.RecipientIDs,
		Pinned: form.Pinned, Urgent: form.Urgent,
	}); err != nil {
		if isUnprocessable(err) {
			return fieldError("recipient_ids", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pengumuman dibuat.")
}

// PublishAnnouncement releases a draft.
func PublishAnnouncement(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("announcement"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := communication.PublishAnnouncement(r, id, nil); err != nil {
		if isUnprocessable(err) {
			return web.Back().With("error", unprocessableMessage(err))
		}

		return web.Fail(err)
	}

	return web.Back().With("status", "Pengumuman diterbitkan.")
}
