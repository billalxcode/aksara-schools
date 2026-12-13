package documents

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"html/template"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/modules/documents/models"
	"app/modules/platform"
)

// PermissionTemplatesManage guards template changes and document rendering.
const PermissionTemplatesManage = "documents.templates.manage"

const (
	maxTemplateBody = 50000
	maxTemplateData = 64 << 10
	maxRenderedHTML = 1 << 20
)

var (
	templateKeyPattern    = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	documentEntityPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)
	documentIDPattern     = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// TemplateInput describes a document template.
type TemplateInput struct {
	Key  string
	Name string
	Type string
	Body string
}

// CreateTemplate stores a version 1 template for the school in ctx.
func CreateTemplate(ctx context.Context, in TemplateInput) (*models.DocumentTemplate, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	validated, err := validateTemplate(in)
	if err != nil {
		return nil, err
	}

	row := &models.DocumentTemplate{
		SchoolID: schoolID,
		Key:      validated.Key,
		Name:     validated.Name,
		Type:     validated.Type,
		Body:     validated.Body,
		Version:  1,
		IsActive: true,
	}
	if err := model.Create(ctx, row); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunci template sudah dipakai.")
		}

		return nil, err
	}

	return row, nil
}

// UpdateTemplate replaces a template's name, type, and body and bumps its
// version. The key never changes.
func UpdateTemplate(ctx context.Context, templateID int64, in TemplateInput) (*models.DocumentTemplate, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.DocumentTemplate]().
		WhereEq("id", templateID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Template tidak ditemukan.")
		}

		return nil, err
	}

	validated, err := validateTemplate(TemplateInput{Key: row.Key, Name: in.Name, Type: in.Type, Body: in.Body})
	if err != nil {
		return nil, err
	}

	if err := model.Update(ctx, &row, db.Values{
		"name":    validated.Name,
		"type":    validated.Type,
		"body":    validated.Body,
		"version": row.Version + 1,
	}); err != nil {
		return nil, err
	}

	return &row, nil
}

// Templates lists the school's templates by key.
func Templates(ctx context.Context) ([]models.DocumentTemplate, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.DocumentTemplate]().WhereEq("school_id", schoolID).OrderBy("key").Get(ctx)
}

// RenderInput describes one document to render.
type RenderInput struct {
	TemplateID int64
	Data       map[string]any
	EntityType string
	EntityID   string
	CreatedBy  *int64
}

// RenderDocument renders an active template and stores the result with its
// data and template version.
func RenderDocument(ctx context.Context, in RenderInput) (*models.GeneratedDocument, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	row, err := model.Query[models.DocumentTemplate]().
		WhereEq("id", in.TemplateID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Template tidak ditemukan.")
		}

		return nil, err
	}
	if !row.IsActive {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Template tidak aktif.")
	}

	data := in.Data
	if data == nil {
		data = map[string]any{}
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	if len(encoded) > maxTemplateData {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Data dokumen terlalu besar.")
	}

	entityType := strings.TrimSpace(in.EntityType)
	entityID := strings.TrimSpace(in.EntityID)
	if (entityType == "") != (entityID == "") {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Entity type dan ID harus berpasangan.")
	}
	if entityType != "" {
		if len(entityType) > 100 || !documentEntityPattern.MatchString(entityType) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Entity type tidak valid.")
		}
		if len(entityID) > 100 || !documentIDPattern.MatchString(entityID) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Entity ID tidak valid.")
		}
	}

	parsed, err := template.New(row.Key).Option("missingkey=error").Parse(row.Body)
	if err != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Template tidak valid.")
	}

	var buffer bytes.Buffer
	if err := parsed.Execute(&buffer, data); err != nil {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Data tidak lengkap untuk template.")
	}
	if buffer.Len() > maxRenderedHTML {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Hasil dokumen terlalu besar.")
	}

	document := &models.GeneratedDocument{
		SchoolID:        schoolID,
		TemplateID:      &row.ID,
		TemplateKey:     row.Key,
		TemplateVersion: row.Version,
		Data:            db.NewJSON(data),
		RenderedHTML:    buffer.String(),
		RenderedAt:      date.Now(ctx).UTC(),
		CreatedBy:       in.CreatedBy,
	}
	if entityType != "" {
		document.EntityType = &entityType
		document.EntityID = &entityID
	}
	if err := model.Create(ctx, document); err != nil {
		return nil, err
	}

	return document, nil
}

// GeneratedDocuments lists the documents of one entity in the school of ctx,
// newest first.
func GeneratedDocuments(ctx context.Context, entityType, entityID string) ([]models.GeneratedDocument, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.GeneratedDocument]().
		WhereEq("school_id", schoolID).
		WhereEq("entity_type", strings.TrimSpace(entityType)).
		WhereEq("entity_id", strings.TrimSpace(entityID)).
		OrderByDesc("id").
		Get(ctx)
}

func validateTemplate(in TemplateInput) (TemplateInput, error) {
	key := strings.TrimSpace(in.Key)
	if len(key) > 60 || !templateKeyPattern.MatchString(key) {
		return TemplateInput{}, web.Errorf(http.StatusUnprocessableEntity, "Kunci template tidak valid.")
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 150 {
		return TemplateInput{}, web.Errorf(http.StatusUnprocessableEntity, "Nama template wajib diisi maksimal 150 karakter.")
	}

	documentType := strings.TrimSpace(in.Type)
	if documentType == "" {
		documentType = "custom"
	}
	if len(documentType) > 40 || !templateKeyPattern.MatchString(documentType) {
		return TemplateInput{}, web.Errorf(http.StatusUnprocessableEntity, "Tipe template tidak valid.")
	}

	body := in.Body
	if body == "" || len(body) > maxTemplateBody {
		return TemplateInput{}, web.Errorf(http.StatusUnprocessableEntity, "Isi template wajib diisi maksimal 50000 karakter.")
	}
	if _, err := template.New(key).Option("missingkey=error").Parse(body); err != nil {
		return TemplateInput{}, web.Errorf(http.StatusUnprocessableEntity, "Template tidak valid.")
	}

	return TemplateInput{Key: key, Name: name, Type: documentType, Body: body}, nil
}
