---
title: "Report Cards Implementation"
feature: "report_cards"
slug: "report_cards"
version: "v1"
status: "draft"
created_at: "2026-12-14T08:00:00Z"
updated_at: "2026-12-14T08:00:00Z"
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
  - registrar
  - student
  - parent
  - principal
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - gradebook
  - attendance_student
  - transcripts
  - promotions_graduation
  - templates_documents
  - branding_theming
dependencies:
  - gradebook
  - attendance_student
  - templates_documents
  - academic_year_terms
tags:
  - report-card
  - rapor
  - pdf
  - publishing
  - approval
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama report_cards: rapor per siswa+semester dari entri nilai, baris per mapel, status draft/published, regenerate draft, publish, daftar/detail dengan baris, permission + policy, kriteria, dan rencana test backend untuk AKSAR-274 sampai AKSAR-277. PDF, approval, tanda tangan, QR, dan koreksi versi ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Report Cards Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `report_cards` dan `report_card_lines` per sekolah.
2. Rapor per siswa + semester dari entri nilai yang ada, dengan kelas dan tahun ajaran dari enrollment aktif.
3. Status draft/published/archived dan regenerate hanya saat draft.
4. API generate, publish, daftar, dan detail dengan baris.
5. Permission `learning.report_cards.manage` + policy.
6. Test validasi enrollment, baris nilai, regenerate, publish, isolasi, filter, dan policy.

Fase ini sengaja **tidak** membangun:

- PDF, print, template rapor, branding, letterhead, signature, stamp, seal, QR verification.
- Approval berjenjang (guru mapel → homeroom → principal), komentar workflow, revisi/reject.
- Kehadiran, sikap, ekstrakurikuler, P5, prestasi, remedial, promosi, ranking, GPA, kredit.
- Snapshot template/formula/gradebook version.
- Koreksi berversi, reprint, reissue, revoke, acknowledgement orang tua.
- Notifikasi dan jadwal publish.
- Bilingual/multi-curriculum template.
- Audit dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/report_cards/v1.md` | Tipe rapor, konten wajib, komentar/approval, publish, koreksi/versi, output/template, snapshot |
| `.caches/brainstromings/gradebook/implementation-v1.md` | Sumber nilai |
| `.caches/brainstromings/enrollment/implementation-v1.md` | Kelas siswa |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun dan semester |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-274 | Spesifikasi ini | Dikerjakan |
| AKSAR-275 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-274 |
| AKSAR-276 | Test matrix generate/regenerate/publish/isolasi, check proyek | Menunggu AKSAR-275 |
| AKSAR-277 | Review kesiapan, risiko, readback | Menunggu AKSAR-276 |
| Lanjutan | PDF/template/signature/QR, approval, komentar, attendance/conduct, koreksi versi, acknowledgement, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Rapor | `report_cards` | `learning` |
| F2 | Baris nilai | `report_card_lines` | `learning` |
| F3 | Generate | `learning.GenerateReportCard` | `learning` |
| F4 | Publish | `learning.PublishReportCard` | `learning` |
| F5 | Daftar/detail | `learning.ReportCards`, `ReportCard` | `learning` |
| F6 | Permission + policy | `learning.report_cards.manage`, `policies.ManageReportCards` | `learning` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Guru homeroom | Menyusun rapor bila permission `Belum ditetapkan`. |
| Guru mapel | Memberi nilai/komentar lewat gradebook. |
| Siswa/orang tua | Melihat rapor published `Belum ditetapkan`. |
| Principal | Approval `Belum ditetapkan`. |
| `school_admin` | Mengelola sesuai permission. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `learning.report_cards.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `report_cards`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `class_id` | bigint | FK `classes(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `term_id` | bigint | FK `terms(id)` cascade |
| `status` | varchar(20) | CHECK (`draft`, `published`, `archived`), DEFAULT `draft` |
| `homeroom_note` | text | NULLABLE |
| `principal_note` | text | NULLABLE |
| `generated_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `generated_at` | timestamp UTC | NULLABLE |
| `published_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(student_id, term_id)`, `school_id, class_id, term_id`.

### 6.2 `report_card_lines`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `report_card_id` | bigint | FK `report_cards(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `numeric_score` | decimal(5,2) | NULLABLE |
| `letter_grade` | varchar(5) | NULLABLE |
| `competency` | varchar(50) | NULLABLE |
| `narrative` | text | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(report_card_id, subject_id)`.

### 6.3 Model

- `learning/models.ReportCard` dengan enum `ReportCardStatus`, relasi `Student`, `Class`, `AcademicYear`, `Term`, `Lines` (has_many).
- `learning/models.ReportCardLine` dengan relasi `Subject`.

## 7. API

File: `modules/learning/report_cards.go`.

```go
func GenerateReportCard(ctx context.Context, studentID, termID int64, generatedBy *int64) (*models.ReportCard, error)
func PublishReportCard(ctx context.Context, id int64) (*models.ReportCard, error)
func ReportCards(ctx context.Context, classID, termID int64) ([]models.ReportCard, error)
func ReportCard(ctx context.Context, studentID, termID int64) (*models.ReportCard, error)
```

Aturan:

1. Sekolah dari context; siswa dan semester school-scoped → `404`.
2. Kelas diambil dari enrollment aktif siswa pada tahun ajaran semester; tidak ada → `422`.
3. Rapor unik per siswa+semester.
4. Generate pada rapor `published`/`archived` → `422`.
5. Generate ulang draft menghapus baris lama lalu membuat ulang dari entri nilai siswa pada semester itu (termasuk yang semester NULL? **DEFAULT TEKNIS:** hanya entri dengan `term_id` sama).
6. Satu baris per mapel; baris menyimpan nilai numerik, huruf, kompetensi, dan narasi.
7. Mapel tanpa entri nilai tidak menghasilkan baris.
8. `PublishReportCard`: draft → published + waktu; kedua `422`.
9. `ReportCards(classID, termID)` filter opsional (0 = semua), school-scoped, urut terbaru.
10. `ReportCard(studentID, termID)` memuat baris (eager load) → `404` bila tidak ada.
11. Tidak ada perhitungan nilai baru di rapor; nilai berasal dari gradebook.

## 8. Policy

File: `policies/school.go`.

```go
func ManageReportCards(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `learning.report_cards.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Rapor dan baris selalu sekolah context.
- Siswa lintas sekolah ditolak.
- Tidak ada PDF atau file publik pada fase ini.
- Data nilai mengikuti gradebook.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran rapor | Context + FK + test |
| Kelas salah | Rapor salah kelas | Enrollment tahun semester |
| Draft tertimpa publish | Data hilang | Status check + test |
| Nilai basi | Rapor salah | Generate ulang draft |
| Baris ganda | Data ganda | Unique + delete-recreate |
| Tanpa approval | Rapor belum sah | `Belum ditetapkan` |
| Tanpa versi | Koreksi hilang | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-275

- [ ] Migration dua tabel berjalan.
- [ ] Generate membutuhkan enrollment dan mengisi kelas/tahun.
- [ ] Baris dibuat dari entri nilai semester.
- [ ] Generate ulang draft mengganti baris tanpa duplikasi.
- [ ] Generate pada rapor published `422`.
- [ ] Publish mengisi waktu; kedua `422`.
- [ ] Daftar/detail ter-scope dan detail memuat baris.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `learning`

File: `modules/learning/report_cards_test.go`, package `learning_test`.

| Test | Isi |
| --- | --- |
| `TestGenerateReportCard` | Rapor + kelas/tahun dari enrollment |
| `TestGenerateRequiresEnrollment` | `422` |
| `TestGenerateCopiesGradeLines` | Baris dari grade entries |
| `TestRegenerateReplacesLines` | Tidak ada duplikasi |
| `TestRegeneratePublishedFails` | `422` |
| `TestPublishReportCard` | Published + waktu; kedua `422` |
| `TestReportCardIsSchoolScoped` | `404` |
| `TestReportCardsFilterClassAndTerm` | Filter |
| `TestManageReportCardsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- PDF/print/template/branding/signature/QR, approval, komentar, attendance/conduct, koreksi versi, reprint/reissue/revoke, acknowledgement, notifikasi, snapshot, audit, UI.

## 13. Rencana implementasi file

- `modules/learning/database/migrations/2026_12_14_004500_learning_create_report_cards_table.go`
- `modules/learning/database/migrations/2026_12_14_004510_learning_create_report_card_lines_table.go`
- `modules/learning/database/migrations/migrations.go`
- `modules/learning/models/report_card.go`
- `modules/learning/models/report_card_line.go`
- `modules/learning/report_cards.go`
- `modules/learning/report_cards_test.go`
- `modules/learning/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe rapor dan reporting period | **`Belum ditetapkan`** | `report_cards` v2 |
| Konten wajib (attendance, conduct, P5, ekstrakurikuler, promotion, rank, GPA) | **`Belum ditetapkan`** | `report_cards` v2 |
| Komentar guru/homeroom/principal + template | **`Belum ditetapkan`** | `report_cards` v2 |
| Approval workflow | **`Belum ditetapkan`** | `report_cards` v2 |
| Publish/acknowledgement orang tua | **`Belum ditetapkan`** | `parent_portal` |
| Koreksi berversi, reprint, reissue, revoke | **`Belum ditetapkan`** | `report_cards` v2 |
| PDF/template/branding/signature/QR | **`Belum ditetapkan`** | `templates_documents` + `branding_theming` |
| Snapshot template/formula | **`Belum ditetapkan`** | `report_cards` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
