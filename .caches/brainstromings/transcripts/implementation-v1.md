---
title: "Transcripts Implementation"
feature: "transcripts"
slug: "transcripts"
version: "v1"
status: "draft"
created_at: "2026-12-14T09:00:00Z"
updated_at: "2026-12-14T09:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - registrar
  - student
  - parent
  - teacher
  - platform_admin
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - gradebook
  - report_cards
  - promotions_graduation
  - templates_documents
  - data_privacy
dependencies:
  - gradebook
  - report_cards
  - academic_year_terms
  - templates_documents
tags:
  - transcript
  - cumulative-record
  - gpa
  - verification
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama transcripts: transkrip per siswa+tahun ajaran dari grade entry lintas semester, baris per mapel dengan rata-rata, status draft/published, regenerate draft, publish, daftar/detail, permission + policy, kriteria, dan rencana test backend untuk AKSAR-279 sampai AKSAR-282. GPA, transfer, issuance, QR, dan koreksi versi ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Transcripts Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `transcripts` dan `transcript_lines` per sekolah.
2. Transkrip per siswa + tahun ajaran dari grade entry semua semester pada tahun itu.
3. Satu baris per mapel dengan rata-rata nilai numerik dan huruf/narasi terakhir.
4. Status draft/published/revoked dan regenerate hanya draft.
5. API generate, publish, daftar, detail dengan baris.
6. Permission `learning.transcripts.manage` + policy.
7. Test enrollment, agregasi, regenerate, publish, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- GPA/CGPA, weighted GPA, kredit earned/attempted, ranking, grade point, KKM, konversi skala.
- Transfer transcript, konversi nilai sekolah asal, external records.
- Official/unofficial/graduation/college application variant, watermark, seal, signature, stamp.
- Issuance request, approval, recipient, purpose, consent, holds, fee.
- Correction, reissue, reprint, revocation workflow dan versi dokumen.
- Document numbering, verification code, QR, verification page, hash.
- PDF/print/template/letterhead/branding.
- Conduct/attendance inclusion.
- Audit, retensi, legal hold.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/transcripts/v1.md` | Tipe, konten, kalkulasi, transfer, issuance, koreksi/reissue/revocation, QR, template, permission |
| `.caches/brainstromings/gradebook/implementation-v1.md` | Sumber nilai |
| `.caches/brainstromings/report_cards/implementation-v1.md` | Snapshot per periode |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun dan semester |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-279 | Spesifikasi ini | Dikerjakan |
| AKSAR-280 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-279 |
| AKSAR-281 | Test matrix agregasi/regenerate/publish/isolasi, check proyek | Menunggu AKSAR-280 |
| AKSAR-282 | Review kesiapan, risiko, readback | Menunggu AKSAR-281 |
| Lanjutan | GPA, kredit, ranking, transfer, issuance, QR, PDF, koreksi versi, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Transkrip | `transcripts` | `learning` |
| F2 | Baris mapel | `transcript_lines` | `learning` |
| F3 | Generate | `learning.GenerateTranscript` | `learning` |
| F4 | Publish | `learning.PublishTranscript` | `learning` |
| F5 | Daftar/detail | `learning.Transcripts`, `Transcript` | `learning` |
| F6 | Permission + policy | `learning.transcripts.manage`, `policies.ManageTranscripts` | `learning` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Registrar | Menyusun transkrip bila role memiliki permission. |
| `school_admin` | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Melihat transkrip published `Belum ditetapkan`. |
| Guru | Melihat `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `learning.transcripts.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `transcripts`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `status` | varchar(20) | CHECK (`draft`, `published`, `revoked`), DEFAULT `draft` |
| `notes` | text | NULLABLE |
| `generated_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `generated_at` | timestamp UTC | NULLABLE |
| `published_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(student_id, academic_year_id)`, `school_id, student_id`.

### 6.2 `transcript_lines`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `transcript_id` | bigint | FK `transcripts(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `numeric_score` | decimal(5,2) | NULLABLE |
| `letter_grade` | varchar(5) | NULLABLE |
| `narrative` | text | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(transcript_id, subject_id)`.

### 6.3 Model

- `learning/models.Transcript` dengan enum `TranscriptStatus`, relasi `Student`, `AcademicYear`, `Lines` (has_many).
- `learning/models.TranscriptLine` dengan relasi `Subject`.

## 7. API

File: `modules/learning/transcripts.go`.

```go
func GenerateTranscript(ctx context.Context, studentID, academicYearID int64, generatedBy *int64) (*models.Transcript, error)
func PublishTranscript(ctx context.Context, id int64) (*models.Transcript, error)
func Transcripts(ctx context.Context, studentID int64) ([]models.Transcript, error)
func Transcript(ctx context.Context, studentID, academicYearID int64) (*models.Transcript, error)
```

Aturan:

1. Sekolah dari context; siswa dan tahun school-scoped → `404`.
2. Siswa harus punya minimal satu baris enrollment pada tahun itu → `422`.
3. Semester tahun diambil dari `terms`; grade entry siswa dengan `term_id` tersebut dikumpulkan.
4. Per mapel: rata-rata nilai numerik (2 desimal), huruf dan narasi dari entri terakhir yang terisi.
5. Transkrip unik per siswa+tahun.
6. Generate pada `published`/`revoked` → `422`; regenerate draft menghapus baris lama lalu membuat ulang.
7. `PublishTranscript`: draft → published + waktu; kedua `422`.
8. `Transcripts(studentID)` school-scoped, urut terbaru; `Transcript` eager-load baris → `404` bila tidak ada.
9. Tidak ada GPA/kredit/ranking pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ManageTranscripts(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `learning.transcripts.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Transkrip dan baris selalu sekolah context.
- Siswa lintas sekolah ditolak.
- Tidak ada PDF/verification pada fase ini.
- Data nilai mengikuti gradebook.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran transkrip | Context + FK + test |
| Agregasi salah | Nilai salah | Test contoh independen |
| Draft tertimpa publish | Data hilang | Status check |
| Baris ganda | Data ganda | Unique + delete-recreate |
| Tanpa GPA/kredit | Transkrip tidak resmi | `Belum ditetapkan` |
| Tanpa verifikasi | Dokumen tidak dapat dipercaya | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-280

- [ ] Migration dua tabel berjalan.
- [ ] Generate membutuhkan enrollment dan mengisi tahun.
- [ ] Baris mapel diagregasi dari beberapa semester.
- [ ] Regenerate draft mengganti baris tanpa duplikasi.
- [ ] Generate pada transkrip published `422`.
- [ ] Publish mengisi waktu; kedua `422`.
- [ ] Daftar/detail ter-scope dan detail memuat baris.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `learning`

File: `modules/learning/transcripts_test.go`, package `learning_test`.

| Test | Isi |
| --- | --- |
| `TestGenerateTranscript` | Transkrip + baris rata-rata |
| `TestGenerateRequiresEnrollment` | `422` |
| `TestGenerateAggregatesTerms` | Dua semester rata-rata |
| `TestRegenerateReplacesLines` | Tanpa duplikasi |
| `TestRegeneratePublishedFails` | `422` |
| `TestPublishTranscript` | Published + waktu; kedua `422` |
| `TestTranscriptIsSchoolScoped` | `404` |
| `TestTranscriptsFilterStudent` | Isolasi |
| `TestManageTranscriptsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- GPA, kredit, ranking, transfer, issuance, QR/verifikasi, PDF/template, koreksi/reissue/revocation, watermark/seal/signature, conduct/attendance, audit, retensi, UI.

## 13. Rencana implementasi file

- `modules/learning/database/migrations/2026_12_14_004600_learning_create_transcripts_table.go`
- `modules/learning/database/migrations/2026_12_14_004610_learning_create_transcript_lines_table.go`
- `modules/learning/database/migrations/migrations.go`
- `modules/learning/models/transcript.go`
- `modules/learning/models/transcript_line.go`
- `modules/learning/transcripts.go`
- `modules/learning/transcripts_test.go`
- `modules/learning/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe transkrip final | **`Belum ditetapkan`** | `transcripts` v2 |
| GPA/CGPA/weighted/grade point/KKM | **`Belum ditetapkan`** | `transcripts` v2 |
| Kredit earned/attempted dan ranking | **`Belum ditetapkan`** | `transcripts` v2 |
| Transfer transcript dan konversi | **`Belum ditetapkan`** | `transcripts` v2 |
| Issuance request/approval/recipient/purpose/consent/holds/fee | **`Belum ditetapkan`** | `transcripts` v2 |
| Koreksi/reissue/reprint/revocation dan versi | **`Belum ditetapkan`** | `transcripts` v2 |
| Nomor dokumen, kode verifikasi, QR, hash | **`Belum ditetapkan`** | `templates_documents` |
| PDF/print/template/letterhead/signature/stamp/seal/watermark | **`Belum ditetapkan`** | `templates_documents` + `branding_theming` |
| Conduct/attendance inclusion | **`Belum ditetapkan`** | `transcripts` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
