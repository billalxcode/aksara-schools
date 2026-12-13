---
title: "Custom Fields Implementation"
feature: "custom_fields"
slug: "custom_fields"
version: "v1"
status: "draft"
created_at: "2026-12-13T10:15:00Z"
updated_at: "2026-12-13T10:15:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - teacher
  - staff
  - platform_admin
  - developer
  - qa
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - data_import_export
  - reporting_analytics
  - templates_documents
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - custom-fields
  - metadata
  - schema
  - tenant-config
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama custom_fields: definisi field per sekolah+entity dan nilai bertipe, validasi tipe, opsi select, upsert nilai, isolasi sekolah, permission + policy, kriteria, dan rencana test backend untuk AKSAR-159 sampai AKSAR-162."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Custom Fields — Implementation Specification v1

`.caches/brainstromings/custom_fields/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun mekanik inti yang tercantum di `database_schema`: definisi field per sekolah+entity dan nilai bertipe. Permission per field, conditional logic, reporting, import/export, dan UI tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `custom_field_definitions` dan `custom_field_values`.
2. Tipe field minimal: text, long_text, number, boolean, date, select, multi_select.
3. API definisi: buat dan daftar per entity.
4. API nilai: set (upsert), baca per entity, hapus.
5. Validasi tipe dan opsi.
6. Permission `automation.custom_fields.manage` + policy.
7. Test definisi, nilai, validasi, isolasi sekolah, dan policy.

Fase ini sengaja **tidak** membangun:

- Daftar entity final yang boleh memiliki custom field.
- File/image/relationship/user/student/teacher/class field.
- Section/tab/group, urutan field, placeholder, help text, default value.
- Conditional required/visibility.
- Field-level visibility, edit, export, report permission; klasifikasi sensitif.
- Searchable/filterable/sortable/reporting dimension.
- Import/export, API exposure, webhook, template variable, snapshot dokumen.
- Riwayat/audit nilai, workflow perubahan nilai.
- Perubahan tipe field, rename key, archive field, migrasi data, backfill.
- Uniqueness field, scope per kelas/role/campus.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/custom_fields/v1.md` | Entity, tipe field, key, validasi, visibility, permission, reporting, import/export, versioning |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `custom_field_values` bertipe terpisah |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `validation.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-159 | Spesifikasi ini | Dikerjakan |
| AKSAR-160 | Tabel, model, definisi + nilai API, permission, policy, test dasar | Menunggu AKSAR-159 |
| AKSAR-161 | Test matrix tipe/validasi/isolasi, check proyek | Menunggu AKSAR-160 |
| AKSAR-162 | Review kesiapan, risiko, readback | Menunggu AKSAR-161 |
| Fase lanjutan | Entity final, file/relationship, conditional, per-field permission, reporting, import/export, migrasi tipe, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Definisi field | `custom_field_definitions` | `automation` |
| F2 | Nilai field | `custom_field_values` | `automation` |
| F3 | Buat definisi | `automation.CreateFieldDefinition` | `automation` |
| F4 | Daftar definisi | `automation.FieldDefinitions` | `automation` |
| F5 | Set nilai | `automation.SetFieldValue` | `automation` |
| F6 | Baca nilai | `automation.FieldValues` | `automation` |
| F7 | Hapus nilai | `automation.DeleteFieldValue` | `automation` |
| F8 | Permission + policy | `automation.custom_fields.manage`, `policies.ManageCustomFields` | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola definisi/nilai bila role memiliki permission. |
| Guru/staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `developer` | Memakai API. |
| `qa` | Menjalankan matriks test. |

- Permission `automation.custom_fields.manage` masuk Metadata automation; seeding lintas modul **`Belum ditetapkan`** (test memakai factory).
- Per-field permission **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `custom_field_definitions`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `entity_type` | varchar(100) | NOT NULL |
| `key` | varchar(60) | NOT NULL |
| `label` | varchar(150) | NOT NULL |
| `field_type` | varchar(20) | CHECK (`text`, `long_text`, `number`, `boolean`, `date`, `select`, `multi_select`) |
| `is_required` | boolean | NOT NULL DEFAULT false |
| `options` | jsonb | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, entity_type, key)`.

### 6.2 `custom_field_values`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `definition_id` | bigint | FK `custom_field_definitions(id)` cascade |
| `entity_type` | varchar(100) | NOT NULL |
| `entity_id` | varchar(100) | NOT NULL |
| `value_text` | text | NULLABLE |
| `value_number` | decimal(15,2) | NULLABLE |
| `value_date` | timestamp UTC | NULLABLE |
| `value_json` | jsonb | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(definition_id, entity_id)`, `school_id, entity_type, entity_id`.

### 6.3 Model

- `automation/models.CustomFieldDefinition` + enum `CustomFieldType`.
- `automation/models.CustomFieldValue` dengan relasi `Definition`.

## 7. API definisi

File: `modules/automation/custom_fields.go`.

```go
type FieldDefinitionInput struct {
	EntityType string
	Key        string
	Label      string
	FieldType  models.CustomFieldType
	IsRequired bool
	Options    []string
}

func CreateFieldDefinition(ctx context.Context, in FieldDefinitionInput) (*models.CustomFieldDefinition, error)
func FieldDefinitions(ctx context.Context, entityType string) ([]models.CustomFieldDefinition, error)
```

Aturan:

1. Sekolah dari context.
2. `entity_type` pola `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`, maks 100.
3. `key` pola `^[a-z][a-z0-9_]*$`, maks 60; unik per sekolah+entity.
4. `label` wajib 1–150.
5. Tipe harus valid.
6. Opsi hanya untuk `select`/`multi_select`: 1–50 opsi unik, masing-masing 1–100 karakter. Tipe lain wajib tanpa opsi.
7. `FieldDefinitions` school-scoped, urut `key`.

## 8. API nilai

```go
type FieldValue struct {
	Definition models.CustomFieldDefinition
	Value      any
}

func SetFieldValue(ctx context.Context, definitionID int64, entityID string, value any) (*models.CustomFieldValue, error)
func FieldValues(ctx context.Context, entityType, entityID string) ([]FieldValue, error)
func DeleteFieldValue(ctx context.Context, definitionID int64, entityID string) error
```

Aturan:

1. Definisi dimuat school-scoped; bukan sekolah context → `404`.
2. `entity_id` pola `^[A-Za-z0-9_-]+$`, maks 100.
3. Nilai divalidasi sesuai tipe:

| Tipe | Input diterima | Kolom |
| --- | --- | --- |
| `text`, `long_text` | string | `value_text` |
| `select` | string salah satu opsi | `value_text` |
| `number` | `numeric.Decimal`, string angka, int/int64, float64 | `value_number` |
| `boolean` | bool | `value_json` |
| `date` | `time.Time` atau string RFC3339 | `value_date` |
| `multi_select` | array string unik, semua opsi | `value_json` |

4. `text` maks 1000, `long_text` maks 10000 (**DEFAULT TEKNIS**).
5. Set bersifat upsert per `(definition_id, entity_id)`; kolom nilai lain dikosongkan.
6. `FieldValues` mengembalikan semua definisi entity dengan nilai `nil` bila belum diisi.
7. `DeleteFieldValue` school-scoped dan no-op bila tidak ada.
8. `is_required` tidak ditegakkan di sini: validasi entity saat simpan domain **`Belum ditetapkan`**.

## 9. Policy

File: `policies/school.go`.

```go
func ManageCustomFields(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `automation.custom_fields.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 10. Tenant isolation dan keamanan

- Definisi dan nilai selalu sekolah context.
- Nilai tidak dapat dibaca/diubah lintas sekolah.
- Tipe nilai divalidasi; tidak ada eksekusi dari `value_json`.
- Field sensitif dan per-field permission **`Belum ditetapkan`**.
- Tidak ada PII khusus yang disimpan otomatis.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data | Context + unique + test |
| Nilai salah tipe | Data rusak | Validasi per tipe |
| Opsi tidak valid | Nilai asing | Cek opsi + test |
| Duplikasi definisi | Ambigu | Unique sekolah+entity+key |
| Schema drift | Report rusak | Migrasi tipe `Belum ditetapkan` |
| Tanpa per-field permission | Kebocoran | `Belum ditetapkan` |

## 12. Kriteria selesai AKSAR-160

- [ ] Migration dua tabel berjalan.
- [ ] Definisi dibuat dengan validasi lengkap.
- [ ] Duplikasi key `422`.
- [ ] Semua tipe nilai dapat disimpan dan dibaca kembali.
- [ ] Nilai select/multi-select harus dari opsi.
- [ ] Upsert menimpa nilai lama tanpa baris ganda.
- [ ] Cross-school `404`.
- [ ] Hapus nilai bekerja.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `automation`

File: `modules/automation/custom_fields_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestCreateFieldDefinition` | Tersimpan + opsi |
| `TestCreateFieldDefinitionValidates` | Entity/key/label/tipe/opsi |
| `TestDefinitionIsSchoolScoped` | A vs B |
| `TestDuplicateKeyRejected` | `422` |
| `TestSetAndReadValues` | Semua tipe |
| `TestSelectValueMustBeOption` | `422` |
| `TestMultiSelectValueMustBeOptions` | `422` |
| `TestSetValueUpserts` | Satu baris |
| `TestSetValueIsSchoolScoped` | `404` |
| `TestDeleteFieldValue` | Hilang; no-op |
| `TestManageCustomFieldsPolicy` | Allow/deny/other school |

### 13.2 Test yang tidak dijalankan

- Entity final, file/relationship, conditional, per-field permission, searchable/reporting, import/export, webhook, template, snapshot, history/audit, tipe change/migrasi, unique value, scope, UI.

## 14. Rencana implementasi file

- `modules/automation/database/migrations/2026_12_13_002200_automation_create_custom_field_definitions_table.go`
- `modules/automation/database/migrations/2026_12_13_002210_automation_create_custom_field_values_table.go`
- `modules/automation/database/migrations/migrations.go`
- `modules/automation/models/custom_field_definition.go`
- `modules/automation/models/custom_field_value.go`
- `modules/automation/custom_fields.go`
- `modules/automation/custom_fields_test.go`
- `modules/automation/module.go` (tabel + permission)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Entity final | **`Belum ditetapkan`** | `custom_fields` v2 |
| Tipe field lengkap (file, image, relationship, user, class) | **`Belum ditetapkan`** | `custom_fields` v2 |
| Validasi lanjutan (regex, min/max, unique, date range) | **`Belum ditetapkan`** | `custom_fields` v2 |
| Conditional required/visibility | **`Belum ditetapkan`** | `custom_fields` v2 |
| Per-field visibility/edit/export/report permission | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Klasifikasi sensitif dan masking | **`Belum ditetapkan`** | `data_privacy` |
| Section/group/ordering/help/placeholder/default | **`Belum ditetapkan`** | `custom_fields` v2 |
| Searchable/filterable/sortable/reporting | **`Belum ditetapkan`** | `reporting_analytics` |
| Import/export, API, webhook, template, snapshot | **`Belum ditetapkan`** | `data_import_export` + `templates_documents` |
| History/audit nilai | **`Belum ditetapkan`** | `audit_logs` |
| Perubahan tipe/rename/archive/migrasi data | **`Belum ditetapkan`** | `custom_fields` v2 |
| UI/form | **`Belum ditetapkan`** | portal terkait |
