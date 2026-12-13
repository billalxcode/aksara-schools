---
title: "Student Discipline Implementation"
feature: "student_discipline"
slug: "student_discipline"
version: "v1"
status: "draft"
created_at: "2026-12-14T11:00:00Z"
updated_at: "2026-12-14T11:00:00Z"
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
  - principal
  - counselor
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - report_cards
  - counseling
  - notifications
  - audit_logs
  - data_privacy
dependencies:
  - student_management
  - roles_permissions
  - notifications
  - file_documents
tags:
  - discipline
  - conduct
  - incidents
  - safeguarding
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama student_discipline: kategori pelanggaran per sekolah dan insiden siswa dengan poin snapshot, status open/resolved, resolusi, ringkasan poin, permission + policy, kriteria, dan rencana test backend untuk AKSAR-289 sampai AKSAR-292. Evidence, konsekuensi, banding, dan safeguarding ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Student Discipline Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `discipline_categories` dan `discipline_incidents` per sekolah.
2. Kategori dengan tingkat keparahan dan poin.
3. Pencatatan insiden siswa dengan snapshot poin, tanggal kejadian, deskripsi, pelapor.
4. Status `open` → `resolved` dengan tindakan dan penyelesai.
5. Daftar insiden dan ringkasan poin.
6. Permission view/manage + policy.
7. Test kategori, insiden, validasi, isolasi, resolusi, ringkasan, dan policy.

Fase ini sengaja **tidak** membangun:

- Bukti, saksi, rantai penyimpanan, verifikasi.
- Investigasi, review, approval berjenjang.
- Konsekuensi detail (peringatan, konseling, skorsing, restorative, denda).
- Conduct grade, ambang poin, reset, dampak rapor/promosi.
- Notifikasi siswa/orang tua/guru.
- Follow-up task/SLA/escalation.
- Banding, koreksi/retraksi, history, legal hold.
- Tingkat kerahasiaan dan safeguarding/child protection escalation.
- Laporan, ekspor, PDF.
- Retensi, audit, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/student_discipline/v1.md` | Sistem conduct, tipe insiden, severity, konsekuensi, notifikasi, kerahasiaan, review/koreksi/banding, proses, laporan |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-289 | Spesifikasi ini | Dikerjakan |
| AKSAR-290 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-289 |
| AKSAR-291 | Test matrix validasi/isolasi/resolusi/ringkasan, check proyek | Menunggu AKSAR-290 |
| AKSAR-292 | Review kesiapan, risiko, readback | Menunggu AKSAR-291 |
| Lanjutan | Bukti, investigasi, approval, konsekuensi, conduct grade, notifikasi, banding, koreksi, safeguarding, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Kategori pelanggaran | `discipline_categories` | `people` |
| F2 | Insiden siswa | `discipline_incidents` | `people` |
| F3 | Buat/daftar kategori | `people.CreateDisciplineCategory`, `DisciplineCategories` | `people` |
| F4 | Catat/daftar insiden | `people.RecordIncident`, `Incidents` | `people` |
| F5 | Resolusi | `people.ResolveIncident` | `people` |
| F6 | Ringkasan poin | `people.DisciplineSummaryOf` | `people` |
| F7 | Permission + policy | `people.discipline.view/manage`, `policies.ViewDiscipline`/`ManageDiscipline` | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mencatat/menyelesaikan insiden bila role memiliki permission. |
| Guru/staff | Melaporkan insiden sesuai permission; matrix **`Belum ditetapkan`**. |
| Principal/counselor | Konfidensial `Belum ditetapkan`. |
| Siswa/orang tua | Melihat insiden anak/sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.discipline.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `discipline_categories`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `severity` | varchar(20) | CHECK (`minor`, `moderate`, `major`), DEFAULT `minor` |
| `points` | integer | NOT NULL DEFAULT 0 |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `discipline_incidents`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `category_id` | bigint | FK `discipline_categories(id)` restrict |
| `reported_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `occurred_on` | date | NOT NULL |
| `description` | text | NOT NULL |
| `action_taken` | text | NULLABLE |
| `points` | integer | NOT NULL (snapshot) |
| `status` | varchar(20) | CHECK (`open`, `resolved`, `closed`), DEFAULT `open` |
| `resolved_at` | timestamp UTC | NULLABLE |
| `resolved_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, student_id, status`, `occurred_on`, `category_id`.

### 6.3 Model

- `people/models.DisciplineCategory` dengan enum `IncidentSeverity`.
- `people/models.DisciplineIncident` dengan enum `IncidentStatus`, relasi `Student`, `Category`, `Reporter`, `Resolver`.

## 7. API

File: `modules/people/discipline.go`.

```go
type DisciplineCategoryInput struct {
	Code     string
	Name     string
	Severity models.IncidentSeverity
	Points   int
}

type IncidentInput struct {
	StudentID  int64
	CategoryID int64
	OccurredOn date.Date
	Description string
	ReportedBy *int64
}

type DisciplineSummary struct {
	Points int
	Open   int
	Total  int
}

func CreateDisciplineCategory(ctx context.Context, in DisciplineCategoryInput) (*models.DisciplineCategory, error)
func DisciplineCategories(ctx context.Context) ([]models.DisciplineCategory, error)
func RecordIncident(ctx context.Context, in IncidentInput) (*models.DisciplineIncident, error)
func Incidents(ctx context.Context, studentID int64, status models.IncidentStatus) ([]models.DisciplineIncident, error)
func ResolveIncident(ctx context.Context, id int64, action string, resolvedBy *int64) (*models.DisciplineIncident, error)
func DisciplineSummaryOf(ctx context.Context, studentID int64) (DisciplineSummary, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Kategori: kode pola `^[a-z][a-z0-9_]*$` maks 30 unik; nama 1–100; severity valid (default `minor`); poin 0–1000.
3. Insiden: siswa dan kategori sekolah context → `404`; tanggal kejadian wajib, tidak boleh masa depan → `422`; deskripsi 1–5000; poin = snapshot kategori; status `open`.
4. `Incidents(studentID, status)`: `studentID` 0 = semua; status opsional valid; urut kejadian terbaru.
5. `ResolveIncident`: baris school-scoped → `404`; hanya `open`; tindakan trim 1–2000; mengisi `resolved_at`/`resolved_by`; kedua `422`.
6. `DisciplineSummaryOf`: siswa school-scoped → `404`; total poin, jumlah open, total insiden.

## 8. Policy

File: `policies/school.go`.

```go
func ViewDiscipline(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageDiscipline(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `people.discipline.view`; manage wajib `people.discipline.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Insiden dan kategori selalu sekolah context.
- Data disiplin sensitif: akses school-scoped + permission; per-field/confidentiality `Belum ditetapkan`.
- Tidak ada notifikasi orang tua pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data sensitif | Context + FK + test |
| Poin berubah | Snapshot salah | Simpan snapshot + test |
| Tanggal masa depan | Data salah | Validasi |
| Insiden ditutup ganda | Status tidak konsisten | Status check + test |
| Tanpa evidence | Keputusan lemah | Fase berikutnya |
| Tanpa safeguarding | Risiko anak | `Belum ditetapkan`; jangan pakai untuk kasus serius |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-290

- [ ] Migration dua tabel berjalan.
- [ ] Kategori dibuat; duplikat `422`; validasi `422`.
- [ ] Insiden menyimpan snapshot poin dan status open.
- [ ] Tanggal masa depan `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] Resolusi mengisi tindakan/waktu/user; kedua `422`.
- [ ] Ringkasan poin/open/total benar.
- [ ] Daftar ter-scope dan terfilter.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/discipline_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreateDisciplineCategory` | Tersimpan + daftar |
| `TestCategoryValidates` | Kode/nama/severity/poin |
| `TestCategoryDuplicate` | `422` |
| `TestRecordIncident` | Snapshot poin + status open |
| `TestIncidentValidates` | Deskripsi/tanggal |
| `TestIncidentRelationsAreSchoolScoped` | `404` siswa/kategori |
| `TestResolveIncident` | Resolved + metadata; kedua `422` |
| `TestIncidentsFilter` | Siswa/status |
| `TestIncidentsAreSchoolScoped` | A vs B |
| `TestDisciplineSummary` | Poin/open/total |
| `TestViewDisciplinePolicy` | Allow/deny |
| `TestManageDisciplinePolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Bukti, saksi, investigasi, approval, konsekuensi, conduct grade, ambang/reset, rapor/promosi, notifikasi, follow-up, banding, koreksi, safeguarding, laporan, retensi, audit, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_14_004800_people_create_discipline_categories_table.go`
- `modules/people/database/migrations/2026_12_14_004810_people_create_discipline_incidents_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/discipline_category.go`
- `modules/people/models/discipline_incident.go`
- `modules/people/discipline.go`
- `modules/people/discipline_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe insiden dan severity final | **`Belum ditetapkan`** | `student_discipline` v2 |
| Konsekuensi dan restorative | **`Belum ditetapkan`** | `student_discipline` v2 |
| Conduct grade, poin, ambang, reset | **`Belum ditetapkan`** | `student_discipline` v2 |
| Dampak rapor dan promosi | **`Belum ditetapkan`** | `report_cards` + `promotions_graduation` |
| Notifikasi siswa/orang tua | **`Belum ditetapkan`** | `notifications` v2 |
| Follow-up task/SLA | **`Belum ditetapkan`** | `student_discipline` v2 |
| Banding, koreksi, history | **`Belum ditetapkan`** | `student_discipline` v2 |
| Confidentiality dan safeguarding | **`Belum ditetapkan`** | `data_privacy` + `security_compliance` |
| Laporan dan ekspor | **`Belum ditetapkan`** | `reporting_analytics` |
| Retensi dan audit | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
