---
title: "Gradebook Implementation"
feature: "gradebook"
slug: "gradebook"
version: "v1"
status: "draft"
created_at: "2026-12-14T07:00:00Z"
updated_at: "2026-12-14T07:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - teacher
  - school_admin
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
  - exams_assessments
  - homework_assignments
  - report_cards
  - transcripts
  - attendance_student
  - promotions_graduation
dependencies:
  - classes_sections
  - subjects_courses
  - teacher_assignments
  - academic_year_terms
tags:
  - grades
  - gradebook
  - scoring
  - weighting
  - comments
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama gradebook: entri nilai per siswa+mapel+semester dengan skor numerik, huruf, kompetensi, narasi, status draft/published; rata-rata dihitung dari asesmen; upsert, publish, daftar, permission + policy, kriteria, dan rencana test backend untuk AKSAR-269 sampai AKSAR-272. Bobot kategori, KKM, dan rapor ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Gradebook Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `grade_entries` per sekolah.
2. Rata-rata nilai mapel dari asesmen yang sudah ada.
3. Entri nilai final manual: numerik, huruf, kompetensi, narasi.
4. Status draft → published dengan waktu publikasi.
5. API hitung rata-rata, simpan, publish, daftar.
6. Permission `learning.grades.manage` + policy.
7. Test perhitungan, upsert, validasi, isolasi, publish, dan policy.

Fase ini sengaja **tidak** membangun:

- Kategori berbobot, bobot asesmen, drop lowest, extra credit.
- KKM per mapel/kelas/track/curriculum, konversi huruf otomatis, grade point.
- Perhitungan final per grading period/tahun, remedial/makeup/curve/adjustment.
- Teacher override dengan alasan, history koreksi, unlock/approval, lock period.
- Release terjadwal, notifikasi siswa/orang tua.
- Ranking, analitik distribusi, item analysis, remedial/honors list.
- Integrasi rapor, transkrip, promosi, kelulusan.
- Snapshot publikasi penuh.
- Export PDF/XLSX/CSV.
- Per-field visibility dan guardian permission.
- Audit dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/gradebook/v1.md` | Kategori, bobot, skala, perhitungan, release, koreksi, lock, visibilitas, laporan |
| `.caches/brainstromings/exams_assessments/implementation-v1.md` | Asesmen dan skor |
| `.caches/brainstromings/report_cards/v1.md` | Konsumen nilai final `Belum ditetapkan` |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `queries.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-269 | Spesifikasi ini | Dikerjakan |
| AKSAR-270 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-269 |
| AKSAR-271 | Test matrix perhitungan/upsert/validasi/isolasi, check proyek | Menunggu AKSAR-270 |
| AKSAR-272 | Review kesiapan, risiko, readback | Menunggu AKSAR-271 |
| Lanjutan | Bobot kategori, KKM, konversi, lock, koreksi, rapor, analitik, ekspor, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Entri nilai | `grade_entries` | `learning` |
| F2 | Simpan nilai | `learning.SaveGradeEntry` | `learning` |
| F3 | Publikasikan | `learning.PublishGradeEntry` | `learning` |
| F4 | Daftar nilai | `learning.GradeEntries` | `learning` |
| F5 | Rata-rata mapel | `learning.ComputeSubjectAverage` | `learning` |
| F6 | Permission + policy | `learning.grades.manage`, `policies.ManageGrades` | `learning` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Guru | Menyimpan/menerbitkan nilai bila role memiliki permission. |
| Siswa/orang tua | Melihat nilai published `Belum ditetapkan`. |
| `school_admin` | Koreksi sesuai permission; matrix **`Belum ditetapkan`**. |
| Principal/registrar | Sesuai permission. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `learning.grades.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `grade_entries`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `subject_id` | bigint | FK `subjects(id)` cascade |
| `term_id` | bigint | NULLABLE FK `terms(id)` null on delete |
| `numeric_score` | decimal(5,2) | NULLABLE |
| `letter_grade` | varchar(5) | NULLABLE |
| `competency` | varchar(50) | NULLABLE |
| `narrative` | text | NULLABLE |
| `status` | varchar(20) | CHECK (`draft`, `published`), DEFAULT `draft` |
| `entered_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `published_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (student_id, subject_id) WHERE term_id IS NULL`.
- `UNIQUE (student_id, subject_id, term_id) WHERE term_id IS NOT NULL`.
- `school_id, student_id`.

**DEFAULT TEKNIS:** satu entri per siswa+mapel+semester (atau tahun bila semester NULL).

### 6.2 Model

`learning/models.GradeEntry` dengan enum `GradeStatus`.

## 7. API

File: `modules/learning/grades.go`.

```go
type GradeInput struct {
	StudentID    int64
	SubjectID    int64
	TermID       *int64
	NumericScore *numeric.Decimal
	LetterGrade  string
	Competency   string
	Narrative    string
	EnteredBy    *int64
}

func ComputeSubjectAverage(ctx context.Context, studentID, subjectID int64, termID *int64) (numeric.Decimal, bool, error)
func SaveGradeEntry(ctx context.Context, in GradeInput) (*models.GradeEntry, error)
func PublishGradeEntry(ctx context.Context, id int64) (*models.GradeEntry, error)
func GradeEntries(ctx context.Context, studentID int64) ([]models.GradeEntry, error)
```

Aturan:

1. Sekolah dari context; siswa, mapel, semester school-scoped → `404`.
2. `ComputeSubjectAverage`: ambil asesmen sekolah+mapel (filter semester bila ada), lalu skor siswa untuk asesmen itu; persentase `score/max*100`; rata-rata dibulatkan 2 desimal; tanpa skor → `(0, false, nil)`.
3. `SaveGradeEntry`: minimal satu dari numeric/letter/competency/narrative → `422`.
4. Numerik 0–100 → `422`.
5. Letter maks 5; competency maks 50; narrative maks 2000.
6. Upsert per siswa+mapel+semester; field yang kosong menjadi NULL.
7. `PublishGradeEntry`: draft → published + `published_at`; kedua `422`.
8. `GradeEntries(studentID)` school-scoped, urut `id DESC`.

## 8. Policy

File: `policies/school.go`.

```go
func ManageGrades(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `learning.grades.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Semua baris dan perhitungan sekolah context.
- Siswa/mapel/semester lintas sekolah ditolak.
- Nilai student lain tidak dapat dibaca lewat filter.
- Tidak ada per-field visibility pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran nilai | Context + FK + test |
| Perhitungan salah | Nilai salah | Test contoh independen |
| Skor di luar rentang | Data rusak | Validasi |
| Entri ganda | Ambiguitas | Partial unique + upsert |
| Publikasi diam-diam | Data belum siap | Status eksplisit |
| Tanpa bobot | Rata-rata tidak sesuai kebijakan | `Belum ditetapkan` |
| Tanpa lock | Koreksi sembarang | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-270

- [ ] Migration `grade_entries` berjalan dengan partial unique.
- [ ] Rata-rata dihitung dari skor asesmen dan filter semester.
- [ ] Tanpa skor → `ok = false`.
- [ ] Entri disimpan dan di-upsert.
- [ ] Validasi minimal satu field, numerik 0–100, panjang field.
- [ ] Relasi sekolah lain `404`.
- [ ] Publikasi mengisi waktu; kedua `422`.
- [ ] Daftar per siswa school-scoped.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `learning`

File: `modules/learning/grades_test.go`, package `learning_test`.

| Test | Isi |
| --- | --- |
| `TestComputeSubjectAverage` | Dua asesmen → rata-rata persentase |
| `TestComputeSubjectAverageWithoutScores` | `ok = false` |
| `TestComputeSubjectAverageFiltersTerm` | Semester |
| `TestSaveGradeEntry` | Tersimpan |
| `TestGradeEntryUpserts` | Satu baris |
| `TestGradeEntryValidates` | Field minimal, numerik, panjang |
| `TestGradeEntryIsSchoolScoped` | `404` |
| `TestPublishGradeEntry` | Published + waktu; kedua `422` |
| `TestGradeEntriesFilterStudent` | Isolasi |
| `TestManageGradesPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Bobot kategori, KKM, konversi huruf, perhitungan periodik/tahunan, remedial, override, koreksi/unlock, release terjadwal, notifikasi, ranking, analitik, rapor, transkrip, promosi, kelulusan, ekspor, audit, UI.

## 13. Rencana implementasi file

- `modules/learning/database/migrations/2026_12_14_004400_learning_create_grade_entries_table.go`
- `modules/learning/database/migrations/migrations.go`
- `modules/learning/models/grade_entry.go`
- `modules/learning/grades.go`
- `modules/learning/grades_test.go`
- `modules/learning/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Bobot kategori/asesmen, drop lowest, extra credit | **`Belum ditetapkan`** | `gradebook` v2 |
| KKM dan konversi huruf/kompetensi | **`Belum ditetapkan`** | `gradebook` v2 |
| Perhitungan final per period/tahun | **`Belum ditetapkan`** | `gradebook` v2 |
| Remedial/makeup/curve/adjustment | **`Belum ditetapkan`** | `gradebook` v2 |
| Override, koreksi, lock, unlock | **`Belum ditetapkan`** | `gradebook` v2 |
| Release terjadwal dan notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Visibilitas siswa/orang tua/per-field | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Ranking dan analitik | **`Belum ditetapkan`** | `reporting_analytics` |
| Rapor/transkrip/promosi/kelulusan | **`Belum ditetapkan`** | `report_cards` + `promotions_graduation` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
