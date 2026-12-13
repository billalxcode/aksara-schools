---
title: "Templates & Documents Implementation"
feature: "templates_documents"
slug: "templates_documents"
version: "v1"
status: "draft"
created_at: "2026-12-13T11:00:00Z"
updated_at: "2026-12-13T11:00:00Z"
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
  - student
  - parent
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - file_documents
  - branding_theming
  - report_cards
  - student_fees_invoices
  - certificates_awards
  - localization_internationalization
dependencies:
  - file_documents
  - branding_theming
  - multi_tenancy
tags:
  - templates
  - documents
  - pdf
  - email
  - print
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama templates_documents: template dokumen per sekolah dengan versi, render HTML aman via html/template, snapshot data + versi ke generated document, daftar dokumen per entity, permission + policy, kriteria, dan rencana test backend untuk AKSAR-164 sampai AKSAR-167. PDF, print, QR, signature, dan numbering ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Templates & Documents — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/templates_documents/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-164 sampai AKSAR-167. Slice pertama: **template tersimpan + render HTML aman + snapshot dokumen**. PDF/print, QR, signature, stamp, numbering, dan reprint tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `document_templates` per sekolah dengan versi.
2. Tabel `generated_documents` sebagai snapshot hasil render.
3. API buat/ubah/daftar template.
4. API render dokumen dan daftar dokumen generated per entity.
5. Render memakai `html/template` (auto-escape, missing key = error).
6. Permission `documents.templates.manage` + policy.
7. Test validasi template, escaping, snapshot, versi, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- PDF, print, letterhead, branding pada output, numbering, QR verification, signature, stamp, seal.
- Platform default template + inheritance/override.
- Template per grade/event/language/curriculum/role/period.
- Rich text editor, variable picker, partial, loop/conditional helper, custom field resolver.
- Approval, publish, schedule, archive, restore versi, correction, reprint, reissue, revocation.
- File/asset template, attachment, email/SMS/WhatsApp sending.
- Snapshot reproducibility policy selain menyimpan HTML + data + versi.
- Audit, retensi, dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/templates_documents/v1.md` | Tipe template, scope, inheritance, konten/variabel, versioning, output, generated document, audit, privasi, retensi |
| `.caches/brainstromings/file_documents/implementation-v1.md` | Penyimpanan file (belum dipakai output) |
| `.caches/brainstromings/branding_theming/implementation-v1.md` | Branding (belum dirender ke dokumen) |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `views.md` (template), `models.md`, `schema.md`, `validation.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-164 | Spesifikasi ini | Dikerjakan |
| AKSAR-165 | Tabel, model, template API, render, snapshot, permission, policy, test dasar | Menunggu AKSAR-164 |
| AKSAR-166 | Test matrix validasi/escaping/snapshot/versi/isolasi, check proyek | Menunggu AKSAR-165 |
| AKSAR-167 | Review kesiapan, risiko, readback | Menunggu AKSAR-166 |
| Fase lanjutan | PDF/print, numbering, QR, signature, inheritance, approval, reprint/reissue, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Template per sekolah | `document_templates` | `documents` |
| F2 | Dokumen generated | `generated_documents` | `documents` |
| F3 | Buat/ubah/daftar template | `documents.CreateTemplate`, `UpdateTemplate`, `Templates` | `documents` |
| F4 | Render aman | `documents.RenderDocument` | `documents` |
| F5 | Snapshot data + versi | `generated_documents` | `documents` |
| F6 | Daftar dokumen per entity | `documents.GeneratedDocuments` | `documents` |
| F7 | Permission + policy | `documents.PermissionTemplatesManage`, `policies.ManageTemplates` | `documents` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola template dan membuat dokumen bila role memiliki permission. |
| Guru/staff | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Menerima dokumen generated `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `developer` | Memakai API dan test. |
| `qa` | Menjalankan matriks test. |

- Permission `documents.templates.manage` dideklarasikan; seeding permission platform **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `document_templates`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `key` | varchar(60) | NOT NULL |
| `name` | varchar(150) | NOT NULL |
| `type` | varchar(40) | NOT NULL DEFAULT `custom` |
| `body` | text | NOT NULL (Go html/template) |
| `version` | integer | NOT NULL DEFAULT 1 |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, key)`.

### 6.2 `generated_documents`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `template_id` | bigint | NULLABLE FK `document_templates(id)` null on delete |
| `template_key` | varchar(60) | NOT NULL (snapshot) |
| `template_version` | integer | NOT NULL (snapshot) |
| `entity_type` | varchar(100) | NULLABLE |
| `entity_id` | varchar(100) | NULLABLE |
| `data` | jsonb | NOT NULL (snapshot input) |
| `rendered_html` | text | NOT NULL |
| `rendered_at` | timestamp UTC | NOT NULL |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, id`, `school_id, entity_type, entity_id`.

- Template tidak dihapus pada fase ini; `nullOnDelete` disiapkan untuk fase reprint/retensi.

### 6.3 Model

- `documents/models.DocumentTemplate`
- `documents/models.GeneratedDocument`

## 7. Template API

File: `modules/documents/templates.go`.

```go
type TemplateInput struct {
	Key  string
	Name string
	Type string
	Body string
}

func CreateTemplate(ctx context.Context, in TemplateInput) (*models.DocumentTemplate, error)
func UpdateTemplate(ctx context.Context, templateID int64, in TemplateInput) (*models.DocumentTemplate, error)
func Templates(ctx context.Context) ([]models.DocumentTemplate, error)
```

Aturan:

1. Sekolah dari context.
2. `key` pola `^[a-z][a-z0-9_]*$`, maks 60, unik per sekolah.
3. `name` wajib 1–150.
4. `type` pola sama, maks 40, default `custom`.
5. `body` wajib 1–50000 dan harus parse sebagai `html/template` dengan `Option("missingkey=error")`.
6. `CreateTemplate` menyimpan versi 1.
7. `UpdateTemplate` hanya template sekolah context (404), menaikkan `version` satu.
8. `Templates` school-scoped, urut `key`.

## 8. Render API

```go
type RenderInput struct {
	TemplateID int64
	Data       map[string]any
	EntityType string
	EntityID   string
}

func RenderDocument(ctx context.Context, in RenderInput) (*models.GeneratedDocument, error)
func GeneratedDocuments(ctx context.Context, entityType, entityID string) ([]models.GeneratedDocument, error)
```

Aturan:

1. Template dimuat school-scoped; bukan milik context → `404`.
2. Template harus `is_active`.
3. `Data` default map kosong; ukuran JSON maks 64 KiB (**DEFAULT TEKNIS**).
4. `EntityType`/`EntityID` opsional, pola masing-masing maks 100; harus berpasangan.
5. Render memakai `html/template` dengan nama template = key, tanpa custom func; nilai di-escape otomatis.
6. Key data yang hilang menyebabkan error render → `422` dengan pesan yang tidak memuat data.
7. Output HTML maks 1 MiB (**DEFAULT TEKNIS**).
8. Baris generated menyimpan template ID, key, versi, data snapshot, HTML hasil, waktu, dan user saat ini bila ada.
9. Perubahan template setelah generate tidak mengubah dokumen lama.
10. `GeneratedDocuments` school-scoped dan entity-scoped, urut `id DESC`.

## 9. Policy

File: `policies/school.go`.

```go
func ManageTemplates(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `documents.templates.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 10. Keamanan

- `html/template` meng-escape nilai; template author tidak dapat memanggil fungsi Go.
- `missingkey=error` mencegah dokumen dengan placeholder kosong.
- Body template tidak dieksekusi sebagai kode.
- Data snapshot disimpan di tabel tenant; akses school-scoped.
- Tidak ada URL eksternal/attachment pada fase ini.
- Template error tidak mencetak data ke pesan.

## 11. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| XSS dari data | Injeksi | `html/template` auto-escape + test |
| Template invalid | Render gagal | Parse saat simpan |
| Snapshot berubah | Dokumen lama berubah | Data + HTML disimpan |
| Lintas sekolah | Kebocoran | Context-scoped + test |
| Template besar | Memori | Batas 50 KB body, 64 KB data, 1 MiB output |
| Tanpa PDF | Output belum final | Fase berikutnya |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 12. Kriteria selesai AKSAR-165

- [ ] Migration dua tabel berjalan.
- [ ] Template dibuat dengan validasi lengkap dan duplikat `422`.
- [ ] Template invalid sintaks `422`.
- [ ] Update menaikkan versi.
- [ ] Render meng-escape data.
- [ ] Missing key `422`.
- [ ] Snapshot key/versi/data/HTML tersimpan.
- [ ] Perubahan template tidak mengubah dokumen lama.
- [ ] Cross-school `404`.
- [ ] Daftar dokumen per entity school-scoped.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 13. Rencana test

### 13.1 Package `documents`

File: `modules/documents/templates_test.go`, package `documents_test`.

| Test | Isi |
| --- | --- |
| `TestCreateTemplate` | Tersimpan versi 1 |
| `TestCreateTemplateValidates` | Key/name/type/body/sintaks |
| `TestDuplicateTemplateKey` | `422` |
| `TestUpdateTemplateBumpsVersion` | Versi 2 |
| `TestTemplatesAreSchoolScoped` | A vs B |
| `TestRenderDocument` | HTML berisi data |
| `TestRenderEscapesData` | `<script>` di-escape |
| `TestRenderMissingKey` | `422` |
| `TestRenderInactiveTemplate` | `422` |
| `TestRenderCrossSchoolTemplate` | `404` |
| `TestGeneratedSnapshotSurvivesTemplateChange` | HTML lama tetap |
| `TestGeneratedDocumentsAreEntityScoped` | Entity lain tidak terlihat |
| `TestManageTemplatesPolicy` | Allow/deny/other school |

### 13.2 Test yang tidak dijalankan

- PDF/print, numbering, QR, signature, stamp, inheritance, approval, reprint/reissue, audit, retensi, UI.

## 14. Rencana implementasi file

- `modules/documents/database/migrations/2026_12_13_002300_documents_create_document_templates_table.go`
- `modules/documents/database/migrations/2026_12_13_002310_documents_create_generated_documents_table.go`
- `modules/documents/database/migrations/migrations.go`
- `modules/documents/models/document_template.go`
- `modules/documents/models/generated_document.go`
- `modules/documents/templates.go`
- `modules/documents/templates_test.go`
- `modules/documents/module.go` (tabel + permission)
- `policies/school.go`

## 15. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe template final dan scope per grade/event/language | **`Belum ditetapkan`** | `templates_documents` v2 |
| Platform default + inheritance/override | **`Belum ditetapkan`** | `templates_documents` v2 |
| Variabel, conditional, loop, partial, custom field | **`Belum ditetapkan`** | `templates_documents` v2 |
| Rich text/sanitasi lanjutan | **`Belum ditetapkan`** | `security_compliance` |
| Approval/publish/schedule/archive/restore | **`Belum ditetapkan`** | `templates_documents` v2 |
| PDF/print/letterhead/branding | **`Belum ditetapkan`** | `templates_documents` v2 |
| Numbering/QR/signature/stamp/seal | **`Belum ditetapkan`** | `templates_documents` v2 |
| Reprint/reissue/revocation/correction | **`Belum ditetapkan`** | `templates_documents` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/editor template | **`Belum ditetapkan`** | portal terkait |
