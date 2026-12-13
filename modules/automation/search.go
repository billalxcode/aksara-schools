package automation

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/automation/models"
	"app/modules/identity"
	"app/modules/platform"
)

var (
	searchEntityPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)
	searchIDPattern         = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	searchPermissionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)
)

// SearchEntry describes a document to project into the search index.
type SearchEntry struct {
	EntityType         string
	EntityID           string
	Title              string
	Content            string
	RequiredPermission string
	Metadata           any
}

// IndexDocument inserts or updates the search projection of one entity in the
// school of ctx.
func IndexDocument(ctx context.Context, entry SearchEntry) (*models.SearchDocument, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	entityType := strings.TrimSpace(entry.EntityType)
	if len(entityType) > 100 || !searchEntityPattern.MatchString(entityType) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe entitas tidak valid.")
	}

	entityID := strings.TrimSpace(entry.EntityID)
	if len(entityID) > 100 || !searchIDPattern.MatchString(entityID) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "ID entitas tidak valid.")
	}

	title := strings.TrimSpace(entry.Title)
	if title == "" || len(title) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Judul wajib diisi maksimal 255 karakter.")
	}

	content := strings.TrimSpace(entry.Content)
	if content == "" {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Konten pencarian wajib diisi.")
	}

	requiredPermission := strings.TrimSpace(entry.RequiredPermission)
	if requiredPermission != "" && (len(requiredPermission) > 120 || !searchPermissionPattern.MatchString(requiredPermission)) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Permission pencarian tidak valid.")
	}
	var permissionPtr *string
	if requiredPermission != "" {
		permissionPtr = &requiredPermission
	}

	metadata, err := platform.RedactJSON(entry.Metadata)
	if err != nil {
		return nil, err
	}

	existing, err := model.Query[models.SearchDocument]().
		WhereEq("school_id", schoolID).
		WhereEq("entity_type", entityType).
		WhereEq("entity_id", entityID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		if err := model.Update(ctx, &existing, db.Values{
			"title":               title,
			"content":             content,
			"required_permission": permissionPtr,
			"metadata":            optionalJSON(metadata),
		}); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	document := &models.SearchDocument{
		SchoolID:           schoolID,
		EntityType:         entityType,
		EntityID:           entityID,
		Title:              title,
		Content:            content,
		RequiredPermission: permissionPtr,
		Metadata:           optionalJSON(metadata),
	}
	if err := model.Create(ctx, document); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Entitas sudah terindeks.")
		}

		return nil, err
	}

	return document, nil
}

// RemoveDocument deletes an entity's projection. A missing row is a no-op.
func RemoveDocument(ctx context.Context, entityType, entityID string) error {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return err
	}

	_, err = model.Query[models.SearchDocument]().
		WhereEq("school_id", schoolID).
		WhereEq("entity_type", strings.TrimSpace(entityType)).
		WhereEq("entity_id", strings.TrimSpace(entityID)).
		Delete(ctx)

	return err
}

// Search runs a full-text query in the school of ctx and keeps only results
// the current member may see.
func Search(ctx context.Context, term string, limit int) ([]models.SearchDocument, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	term = strings.TrimSpace(term)
	if len(term) < 2 || len(term) > 200 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kata kunci harus 2 sampai 200 karakter.")
	}

	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	search := db.FullText{
		Columns:  []string{"title", "content"},
		Terms:    term,
		Language: "simple",
	}

	rows, err := model.Query[models.SearchDocument]().
		WhereEq("school_id", schoolID).
		WhereFullText(search).
		OrderByRelevance(search).
		Limit(limit).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	decisions := make(map[string]bool)
	results := make([]models.SearchDocument, 0, len(rows))
	for _, row := range rows {
		if row.RequiredPermission == nil || *row.RequiredPermission == "" {
			results = append(results, row)

			continue
		}

		permission := *row.RequiredPermission
		allowed, known := decisions[permission]
		if !known {
			allowed, err = identity.Permits(ctx, permission)
			if err != nil {
				return nil, err
			}
			decisions[permission] = allowed
		}
		if allowed {
			results = append(results, row)
		}
	}

	return results, nil
}
