---
title: "Search Implementation"
feature: "search"
slug: "search"
version: "v1"
status: "draft"
created_at: "2026-12-13T06:10:00Z"
updated_at: "2026-12-13T06:10:00Z"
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
  - student
  - parent
  - staff
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - file_documents
  - student_management
  - teacher_management
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - search
  - full-text
  - filters
  - tenant-isolation
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama search: proyeksi search_documents per sekolah, index/upsert/hapus, full-text query dengan filter permission per hasil, isolasi tenant, kriteria, dan rencana test backend untuk AKSAR-119 sampai AKSAR-122."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Search — Implementation Specification v1

`.caches/brainstromings/search/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun proyeksi pencarian dasar di modul `automation` dengan isolasi tenant dan filter permission per hasil, memakai PostgreSQL full-text yang didukung framework.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `search_documents` per sekolah dengan full-text index.
2. API `IndexDocument`, `RemoveDocument`, `Search`.
3. Upsert per `(school_id, entity_type, entity_id)`.
4. Filter `required_permission` per hasil memakai permission user.
5. Metadata diredaksi.
6. Test isolasi tenant, permission, validasi, dan pembaruan.

Fase ini sengaja **tidak** membangun:

- Entity list final dan integrasi otomatis dari modul domain.
- Field-level permission, masking hasil, dan count yang sadar permission.
- Suggestions, fuzzy, typo tolerance, stemming bahasa Indonesia, sinonim.
- OCR, ekstraksi attachment/PDF.
- Filter lanjutan, sorting pilihan, pagination cursor, saved search, riwayat.
- Meilisearch/Typesense/Elasticsearch.
- Job indexing/reindex per tenant atau global, retry stale index.
- Audit, retensi, dan UI search.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/search/v1.md` | Scope, entity, field, sensitive, tenant filter, permission, suggestions, engine, reindex |
| `.caches/brainstromings/module_architecture/v1.md` | `automation` memiliki search projection |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission filter |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `.caches/brainstromings/database_schema/v1.md` | `search_documents` sebagai tabel turunan |
| `go.laravel.com v0.3.0` docs | `queries.md` (full-text), `schema.md`, `models.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-119 | Spesifikasi ini | Dikerjakan |
| AKSAR-120 | Tabel, model, index/remove/search, test dasar | Menunggu AKSAR-119 |
| AKSAR-121 | Test matrix tenant/permission/validasi, check proyek | Menunggu AKSAR-120 |
| AKSAR-122 | Review kesiapan, risiko, readback | Menunggu AKSAR-121 |
| Fase lanjutan | Entity final, integrasi, filter, engine eksternal, reindex job, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Proyeksi dokumen | `search_documents` | `automation` |
| F2 | Index/upsert | `automation.IndexDocument` | `automation` |
| F3 | Hapus index | `automation.RemoveDocument` | `automation` |
| F4 | Query full-text | `automation.Search` | `automation` |
| F5 | Filter permission per hasil | `identity.Permits` | `identity` |
| F6 | Isolasi tenant | `school_id` context | `automation` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Semua user sekolah | Hasil dibatasi permission masing-masing. |
| Modul domain | Memanggil `IndexDocument` dari event/action. |
| `school_admin` | Melihat hasil sesuai permission role. |
| Platform admin | Tidak mendapat akses hasil tenant tanpa membership. |
| `developer` | Memakai API dan test. |

- Permission untuk mengelola index **`Belum ditetapkan`**; indexing adalah API server.
- Filter hasil memakai permission yang disimpan pada dokumen, bukan permission dari input.

## 6. Data dan model

### 6.1 `search_documents`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `entity_type` | varchar(100) | NOT NULL |
| `entity_id` | varchar(100) | NOT NULL |
| `title` | varchar(255) | NOT NULL |
| `content` | text | NOT NULL |
| `required_permission` | varchar(120) | NULLABLE |
| `metadata` | jsonb | NULLABLE, diredaksi |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE(school_id, entity_type, entity_id)`.
- `school_id`.
- Full-text index pada `title` dan `content` (`table.FullText`).

**DEFAULT TEKNIS:** full-text PostgreSQL dengan konfigurasi `simple` (tanpa stemming bahasa); analyser bahasa Indonesia **`Belum ditetapkan`**.

### 6.2 Model

`automation/models.SearchDocument` dengan relasi `School`.

Tabel ini adalah proyeksi turunan; sumber kebenaran tetap tabel domain.

## 7. API pencarian

File: `modules/automation/search.go`.

```go
type SearchEntry struct {
	EntityType         string
	EntityID           string
	Title              string
	Content            string
	RequiredPermission string
	Metadata           any
}

func IndexDocument(ctx context.Context, entry SearchEntry) (*models.SearchDocument, error)
func RemoveDocument(ctx context.Context, entityType, entityID string) error
func Search(ctx context.Context, term string, limit int) ([]models.SearchDocument, error)
```

Aturan `IndexDocument`:

1. Sekolah dari context.
2. `EntityType` pola `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$`, maks 100.
3. `EntityID` pola `^[A-Za-z0-9_-]+$`, maks 100.
4. `Title` wajib 1–255; `Content` wajib (boleh panjang).
5. `RequiredPermission` opsional pola sama dengan permission key, maks 120.
6. `Metadata` dinormalkan dan diredaksi memakai `platform.RedactJSON`.
7. Upsert berdasarkan `(school_id, entity_type, entity_id)`.
8. `SchoolID` dari context, bukan input.

Aturan `Search`:

1. Term di-trim, wajib minimal 2 karakter dan maks 200.
2. Limit default 20, maks 50.
3. Query school-scoped dengan `db.FullText{Columns: []string{"title", "content"}, Terms: term, Language: "simple"}` dan `OrderByRelevance`.
4. Hasil tanpa `required_permission` selalu tampil.
5. Hasil dengan permission hanya tampil bila `identity.Permits(ctx, permission)` benar; tanpa membership → tidak tampil.
6. Filter permission dilakukan setelah query; jumlah hasil bisa kurang dari limit (**DEFAULT TEKNIS** sampai index menyimpan permission set penuh).
7. Tidak ada `school_id` dari input.

Aturan `RemoveDocument`:

1. School-scoped.
2. Tidak ada baris = no-op.

## 8. Tenant isolation dan keamanan

- Setiap baris dan query memuat `school_id` context.
- Dokumen sensitif wajib mengisi `required_permission`.
- Hasil tanpa permission tidak dikembalikan.
- Metadata tidak memuat secret (redaksi).
- Count/suggestion belum ada sehingga belum ada kebocoran lewat agregat.
- Konten dari target adalah data, bukan instruksi.

## 9. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran | School-scoped + test |
| Hasil tanpa permission | Kebocoran | Filter permission + test |
| Index basi | Data salah | Upsert + remove; reindex job `Belum ditetapkan` |
| Sensitive terindeks | Kebocoran | `required_permission` + redaksi metadata |
| Full-text tanpa stemming ID | Hasil kurang | `Belum ditetapkan` |
| Tanpa pagination | Performa | Fase berikutnya |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 10. Kriteria selesai AKSAR-120

- [ ] Migration `search_documents` + full-text index berjalan.
- [ ] `IndexDocument` membuat baris dengan sekolah context.
- [ ] Index entity yang sama memperbarui baris, bukan menduplikasi.
- [ ] `RemoveDocument` menghapus; missing no-op.
- [ ] `Search` menemukan term pada title/content.
- [ ] Sekolah lain tidak terlihat.
- [ ] Hasil tanpa permission disembunyikan; dengan permission tampil.
- [ ] Validasi input `422`.
- [ ] Semua check proyek lulus.

## 11. Rencana test

### 11.1 Package `automation`

File: `modules/automation/search_test.go`, package `automation_test`.

| Test | Isi |
| --- | --- |
| `TestIndexDocument` | Field + sekolah context + metadata diredaksi |
| `TestIndexDocumentUpdates` | Satu baris, nilai baru |
| `TestRemoveDocument` | Hilang; missing no-op |
| `TestSearchFindsTerm` | Title dan content |
| `TestSearchIsSchoolScoped` | A vs B |
| `TestSearchFiltersByPermission` | Tanpa permission vs dengan permission |
| `TestSearchRequiresTerm` | Term pendek/kosong `422` |
| `TestSearchLimit` | Default dan clamp |
| `TestIndexValidates` | Entity/title/content/permission |
| `TestUniquePerEntity` | Unique violation |

### 11.2 Test yang tidak dijalankan

- Entity final, integrasi modul, field-level permission, suggestion, fuzzy, OCR, engine eksternal, reindex job, audit, retensi, UI.

## 12. Rencana implementasi file

- `modules/automation/database/migrations/2026_12_13_001700_automation_create_search_documents_table.go`
- `modules/automation/database/migrations/migrations.go`
- `modules/automation/models/search_document.go`
- `modules/automation/database/factories/search_document.go`
- `modules/automation/search.go`
- `modules/automation/search_test.go`
- `modules/automation/module.go` (daftar tabel)

## 13. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Entity dan field yang diindex | **`Belum ditetapkan`** | `search` v2 |
| Sensitive field yang dilarang | **`Belum ditetapkan`** | `data_privacy` |
| Field-level permission dan masking | **`Belum ditetapkan`** | `search` v2 |
| Suggestion, fuzzy, stemming, sinonim | **`Belum ditetapkan`** | `search` v2 |
| OCR dan ekstraksi dokumen | **`Belum ditetapkan`** | `file_documents` |
| Filter, sorting, pagination, saved search | **`Belum ditetapkan`** | `search` v2 |
| Search engine final | **`Belum ditetapkan`** | `performance_scalability` |
| Reindex job dan stale index | **`Belum ditetapkan`** | `search` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI search | **`Belum ditetapkan`** | portal terkait |
