package automation

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/modules/automation/models"
	"app/modules/platform"
)

// PermissionCustomFieldsManage guards custom field definitions and values.
const PermissionCustomFieldsManage = "automation.custom_fields.manage"

var (
	customFieldEntityPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`)
	customFieldKeyPattern    = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	customFieldIDPattern     = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

// FieldDefinitionInput describes a custom field.
type FieldDefinitionInput struct {
	EntityType string
	Key        string
	Label      string
	FieldType  models.CustomFieldType
	IsRequired bool
	Options    []string
}

// CreateFieldDefinition stores a custom field for the school in ctx.
func CreateFieldDefinition(ctx context.Context, in FieldDefinitionInput) (*models.CustomFieldDefinition, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	entityType := strings.TrimSpace(in.EntityType)
	if len(entityType) > 100 || !customFieldEntityPattern.MatchString(entityType) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe entitas tidak valid.")
	}

	key := strings.TrimSpace(in.Key)
	if len(key) > 60 || !customFieldKeyPattern.MatchString(key) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunci field tidak valid.")
	}

	label := strings.TrimSpace(in.Label)
	if label == "" || len(label) > 150 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Label wajib diisi maksimal 150 karakter.")
	}

	if !in.FieldType.Valid() {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe field tidak valid.")
	}

	options, err := normalizeFieldOptions(in.FieldType, in.Options)
	if err != nil {
		return nil, err
	}

	definition := &models.CustomFieldDefinition{
		SchoolID:   schoolID,
		EntityType: entityType,
		Key:        key,
		Label:      label,
		FieldType:  in.FieldType,
		IsRequired: in.IsRequired,
	}
	if options != nil {
		column := db.NewJSON(options)
		definition.Options = &column
	}

	if err := model.Create(ctx, definition); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Kunci field sudah dipakai pada entitas ini.")
		}

		return nil, err
	}

	return definition, nil
}

// FieldDefinitions lists the school's definitions for an entity type.
func FieldDefinitions(ctx context.Context, entityType string) ([]models.CustomFieldDefinition, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	return model.Query[models.CustomFieldDefinition]().
		WhereEq("school_id", schoolID).
		WhereEq("entity_type", strings.TrimSpace(entityType)).
		OrderBy("key").
		Get(ctx)
}

// FieldValue pairs a definition with the entity's value, which is nil when
// unset.
type FieldValue struct {
	Definition models.CustomFieldDefinition `json:"definition"`
	Value      any                          `json:"value"`
}

// SetFieldValue validates value against the definition and upserts it for the
// entity.
func SetFieldValue(ctx context.Context, definitionID int64, entityID string, value any) (*models.CustomFieldValue, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	definition, err := model.Query[models.CustomFieldDefinition]().
		WhereEq("id", definitionID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "Definisi field tidak ditemukan.")
		}

		return nil, err
	}

	entityID = strings.TrimSpace(entityID)
	if len(entityID) > 100 || !customFieldIDPattern.MatchString(entityID) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "ID entitas tidak valid.")
	}

	encoded, err := encodeCustomValue(&definition, value)
	if err != nil {
		return nil, err
	}

	existing, err := model.Query[models.CustomFieldValue]().
		WhereEq("definition_id", definition.ID).
		WhereEq("entity_id", entityID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		if err := model.Update(ctx, &existing, encoded.columns()); err != nil {
			return nil, err
		}

		return &existing, nil
	}

	row := &models.CustomFieldValue{
		SchoolID:     schoolID,
		DefinitionID: definition.ID,
		EntityType:   definition.EntityType,
		EntityID:     entityID,
	}
	encoded.apply(row)
	if err := model.Create(ctx, row); err != nil {
		return nil, err
	}

	return row, nil
}

// FieldValues returns every definition of the entity type with the entity's
// value or nil.
func FieldValues(ctx context.Context, entityType, entityID string) ([]FieldValue, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	definitions, err := FieldDefinitions(ctx, entityType)
	if err != nil {
		return nil, err
	}

	rows, err := model.Query[models.CustomFieldValue]().
		WhereEq("school_id", schoolID).
		WhereEq("entity_type", strings.TrimSpace(entityType)).
		WhereEq("entity_id", strings.TrimSpace(entityID)).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	byDefinition := make(map[int64]models.CustomFieldValue, len(rows))
	for _, row := range rows {
		byDefinition[row.DefinitionID] = row
	}

	values := make([]FieldValue, 0, len(definitions))
	for _, definition := range definitions {
		item := FieldValue{Definition: definition}
		if row, ok := byDefinition[definition.ID]; ok {
			item.Value = decodeCustomValue(definition.FieldType, row)
		}
		values = append(values, item)
	}

	return values, nil
}

// DeleteFieldValue removes one entity's value. A missing row is a no-op.
func DeleteFieldValue(ctx context.Context, definitionID int64, entityID string) error {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return err
	}

	_, err = model.Query[models.CustomFieldValue]().
		WhereEq("school_id", schoolID).
		WhereEq("definition_id", definitionID).
		WhereEq("entity_id", strings.TrimSpace(entityID)).
		Delete(ctx)

	return err
}

type customValue struct {
	text   *string
	number *numeric.Decimal
	date   *time.Time
	json   *db.JSON[any]
}

func (v customValue) columns() db.Values {
	return db.Values{
		"value_text":   v.text,
		"value_number": v.number,
		"value_date":   v.date,
		"value_json":   v.json,
	}
}

func (v customValue) apply(row *models.CustomFieldValue) {
	row.ValueText, row.ValueNumber, row.ValueDate, row.ValueJSON = v.text, v.number, v.date, v.json
}

func encodeCustomValue(definition *models.CustomFieldDefinition, value any) (customValue, error) {
	switch definition.FieldType {
	case models.CustomFieldText, models.CustomFieldLongText:
		text, ok := value.(string)
		if !ok {
			return customValue{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai harus teks.")
		}
		text = strings.TrimSpace(text)
		limit := 1000
		if definition.FieldType == models.CustomFieldLongText {
			limit = 10000
		}
		if len(text) > limit {
			return customValue{}, web.Errorf(http.StatusUnprocessableEntity, "Teks maksimal %d karakter.", limit)
		}

		return customValue{text: &text}, nil
	case models.CustomFieldSelect:
		text, ok := value.(string)
		if !ok {
			return customValue{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai harus teks.")
		}
		if definition.Options == nil || !slices.Contains(definition.Options.V, text) {
			return customValue{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai tidak ada pada opsi.")
		}

		return customValue{text: &text}, nil
	case models.CustomFieldNumber:
		number, err := customNumber(value)
		if err != nil {
			return customValue{}, err
		}

		return customValue{number: &number}, nil
	case models.CustomFieldBoolean:
		flag, ok := value.(bool)
		if !ok {
			return customValue{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai harus boolean.")
		}

		return customValue{json: optionalJSON(flag)}, nil
	case models.CustomFieldDate:
		parsed, err := customDate(value)
		if err != nil {
			return customValue{}, err
		}

		return customValue{date: &parsed}, nil
	case models.CustomFieldMultiSelect:
		selected, err := customMultiSelect(definition, value)
		if err != nil {
			return customValue{}, err
		}

		return customValue{json: optionalJSON(selected)}, nil
	}

	return customValue{}, web.Errorf(http.StatusUnprocessableEntity, "Tipe field tidak didukung.")
}

func decodeCustomValue(fieldType models.CustomFieldType, row models.CustomFieldValue) any {
	switch fieldType {
	case models.CustomFieldText, models.CustomFieldLongText, models.CustomFieldSelect:
		if row.ValueText != nil {
			return *row.ValueText
		}
	case models.CustomFieldNumber:
		if row.ValueNumber != nil {
			return *row.ValueNumber
		}
	case models.CustomFieldDate:
		if row.ValueDate != nil {
			return *row.ValueDate
		}
	case models.CustomFieldBoolean, models.CustomFieldMultiSelect:
		if row.ValueJSON != nil {
			return row.ValueJSON.V
		}
	}

	return nil
}

func normalizeFieldOptions(fieldType models.CustomFieldType, options []string) ([]string, error) {
	if !fieldType.UsesOptions() {
		if len(options) > 0 {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Opsi hanya untuk select dan multi select.")
		}

		return nil, nil
	}

	seen := make(map[string]bool, len(options))
	normalized := make([]string, 0, len(options))
	for _, option := range options {
		option = strings.TrimSpace(option)
		if option == "" || len(option) > 100 || seen[option] {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Opsi tidak valid.")
		}
		seen[option] = true
		normalized = append(normalized, option)
	}
	if len(normalized) == 0 || len(normalized) > 50 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Opsi harus 1 sampai 50.")
	}

	return normalized, nil
}

func customNumber(value any) (numeric.Decimal, error) {
	switch v := value.(type) {
	case numeric.Decimal:
		return v, nil
	case string:
		parsed, err := numeric.Parse(v)
		if err != nil {
			return numeric.Decimal{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai angka tidak valid.")
		}

		return parsed, nil
	case int:
		return numeric.FromInt(int64(v)), nil
	case int64:
		return numeric.FromInt(v), nil
	case float64:
		parsed, err := numeric.Parse(strconv.FormatFloat(v, 'f', -1, 64))
		if err != nil {
			return numeric.Decimal{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai angka tidak valid.")
		}

		return parsed, nil
	}

	return numeric.Decimal{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai harus angka.")
}

func customDate(value any) (time.Time, error) {
	switch v := value.(type) {
	case time.Time:
		return v.UTC(), nil
	case string:
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return time.Time{}, web.Errorf(http.StatusUnprocessableEntity, "Tanggal harus RFC3339.")
		}

		return parsed.UTC(), nil
	}

	return time.Time{}, web.Errorf(http.StatusUnprocessableEntity, "Nilai harus tanggal.")
}

func customMultiSelect(definition *models.CustomFieldDefinition, value any) ([]string, error) {
	var items []string
	switch v := value.(type) {
	case []string:
		items = v
	case []any:
		for _, item := range v {
			text, ok := item.(string)
			if !ok {
				return nil, web.Errorf(http.StatusUnprocessableEntity, "Setiap opsi harus teks.")
			}
			items = append(items, text)
		}
	default:
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nilai harus daftar opsi.")
	}

	seen := make(map[string]bool, len(items))
	selected := make([]string, 0, len(items))
	for _, item := range items {
		if definition.Options == nil || !slices.Contains(definition.Options.V, item) {
			return nil, web.Errorf(http.StatusUnprocessableEntity, "Nilai tidak ada pada opsi.")
		}
		if !seen[item] {
			seen[item] = true
			selected = append(selected, item)
		}
	}

	return selected, nil
}
