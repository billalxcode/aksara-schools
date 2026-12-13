---
title: "Promotions & Graduation Implementation"
feature: "promotions_graduation"
slug: "promotions_graduation"
version: "v1"
status: "draft"
created_at: "2026-12-14T10:00:00Z"
updated_at: "2026-12-14T10:00:00Z"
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
  - principal
  - teacher
  - student
  - parent
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - gradebook
  - attendance_student
  - report_cards
  - transcripts
  - enrollment
  - certificates_awards
  - academic_year_terms
dependencies:
  - gradebook
  - attendance_student
  - academic_year_terms
  - enrollment
tags:
  - promotion
  - retention
  - graduation
  - rollover
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama promotions_graduation: batch promosi per tahun, keputusan promote/retain/graduate per siswa dengan kelas tujuan, finalisasi transaksional yang menutup enrollment lama dan membuat enrollment baru atau menandai lulus, permission + policy, kriteria, dan rencana test backend untuk AKSAR-284 sampai AKSAR-287. Kriteria otomatis, remedial, sertifikat, dan rollover penuh ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Promotions & Graduation Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `promotion_batches` dan `promotion_decisions` per sekolah.
2. Batch dari satu tahun ajaran ke tahun berikutnya (opsional untuk kelulusan).
3. Keputusan per siswa: `promote`, `retain`, `graduate`.
4. Finalisasi transaksional: menutup enrollment lama dan membuat enrollment tahun berikutnya, atau menandai siswa lulus.
5. API buat batch, daftar, tambah keputusan, daftar keputusan, finalisasi.
6. Permission `people.promotions.manage` + policy.
7. Test validasi, kapasitas, rollback, duplikasi, finalisasi, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Kriteria otomatis nilai/KKM/kehadiran/sikap/kredit/mapel wajib.
- Remedial, makeup, recovery, conditional promotion/graduation.
- Rekomendasi guru/homeroom/principal dan approval multi-step.
- Override dengan alasan/evidence/dual approval.
- Sertifikat, diploma, QR verifikasi, upacara kelulusan.
- Komunikasi siswa/orang tua.
- Rollover penuh (kelas, guru, jadwal, kurikulum, biaya, arsip tahun lama).
- Snapshot kriteria, audit, dan koreksi keputusan.
- Alumni transition detail.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/promotions_graduation/v1.md` | Scope, kriteria, recovery, approval/override, graduation, sertifikat, rollover, snapshot, laporan |
| `.caches/brainstromings/enrollment/implementation-v1.md` | Enrollment dan kapasitas |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas |
| `.caches/brainstromings/student_management/implementation-v1.md` | Status siswa |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun ajaran |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-284 | Spesifikasi ini | Dikerjakan |
| AKSAR-285 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-284 |
| AKSAR-286 | Test matrix finalisasi/rollback/kapasitas/isolasi, check proyek | Menunggu AKSAR-285 |
| AKSAR-287 | Review kesiapan, risiko, readback | Menunggu AKSAR-286 |
| Lanjutan | Kriteria otomatis, remedial, approval, sertifikat, rollover, snapshot, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Batch promosi | `promotion_batches` | `people` |
| F2 | Keputusan siswa | `promotion_decisions` | `people` |
| F3 | Buat/daftar batch | `people.CreatePromotionBatch`, `PromotionBatches` | `people` |
| F4 | Tambah/daftar keputusan | `people.AddPromotionDecision`, `PromotionDecisions` | `people` |
| F5 | Finalisasi | `people.FinalizePromotionBatch` | `people` |
| F6 | Permission + policy | `people.promotions.manage`, `policies.ManagePromotions` | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menjalankan promosi bila role memiliki permission. |
| Principal/registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Rekomendasi `Belum ditetapkan`. |
| Siswa/orang tua | Melihat keputusan `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.promotions.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `promotion_batches`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `from_academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `to_academic_year_id` | bigint | NULLABLE FK `academic_years(id)` null on delete |
| `status` | varchar(20) | CHECK (`draft`, `finalized`, `archived`), DEFAULT `draft` |
| `created_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `finalized_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, from_academic_year_id`.

### 6.2 `promotion_decisions`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `batch_id` | bigint | FK `promotion_batches(id)` cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `from_class_id` | bigint | FK `classes(id)` |
| `to_class_id` | bigint | NULLABLE FK `classes(id)` null on delete |
| `decision` | varchar(20) | CHECK (`promote`, `retain`, `graduate`) |
| `note` | varchar(255) | NULLABLE |
| `applied_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(batch_id, student_id)`.

### 6.3 Model

- `people/models.PromotionBatch` dengan enum `PromotionBatchStatus`, relasi tahun asal/tujuan, `Decisions`.
- `people/models.PromotionDecision` dengan enum `PromotionDecisionType`, relasi `Student`, `FromClass`, `ToClass`.

## 7. API

File: `modules/people/promotions.go`.

```go
func CreatePromotionBatch(ctx context.Context, fromYearID int64, toYearID *int64) (*models.PromotionBatch, error)
func PromotionBatches(ctx context.Context) ([]models.PromotionBatch, error)
func AddPromotionDecision(ctx context.Context, batchID, studentID int64, decision models.PromotionDecisionType, toClassID *int64, note string) (*models.PromotionDecision, error)
func PromotionDecisions(ctx context.Context, batchID int64) ([]models.PromotionDecision, error)
func FinalizePromotionBatch(ctx context.Context, batchID int64) (*models.PromotionBatch, error)
```

Aturan:

1. Sekolah dari context; batch, siswa, kelas selalu school-scoped → `404`.
2. Tahun asal dan tujuan harus sama sekolah; tujuan harus dimulai setelah asal → `422`; tujuan opsional hanya bila semua keputusan `graduate`.
3. Batch harus `draft` untuk menambah keputusan/finalisasi.
4. Siswa harus punya enrollment aktif pada tahun asal → `422`; `from_class_id` diambil dari situ.
5. `graduate`: `to_class_id` harus nil; `promote`/`retain`: `to_class_id` wajib, sekolah context, dan berada pada tahun tujuan batch → `422`. Batch tanpa tahun tujuan tidak boleh promote/retain.
6. `note` maks 255.
7. Satu keputusan per siswa per batch → `422`.
8. Finalisasi minimal satu keputusan → `422`.
9. Finalisasi dalam satu transaksi:
   - enrollment aktif tahun asal ditutup (`ended_on = fromYear.EndsOn`, status `completed`),
   - `graduate` → status siswa `graduated`,
   - `promote`/`retain` → `EnrollStudent` ke kelas tujuan pada tahun tujuan (cek kapasitas),
   - keputusan `applied_at` diisi,
   - batch `finalized`.
10. Kegagalan satu keputusan (mis. kapasitas penuh) membatalkan seluruh finalisasi → error.
11. Finalisasi kedua `422`.

## 8. Policy

File: `policies/school.go`.

```go
func ManagePromotions(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `people.promotions.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Batch, keputusan, siswa, kelas selalu sekolah context.
- Tidak ada data lintas sekolah.
- Finalisasi kapasitas tetap dicek oleh enrollment.
- Sertifikat dan verifikasi `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran keputusan | Context + FK + test |
| Kapasitas penuh | Overfill | Cek enrollment + rollback test |
| Keputusan ganda | Ambiguitas | Unique + test |
| Finalisasi parsial | Data setengah | Transaksi + test |
| Kelas tujuan salah tahun | Penempatan salah | Validasi tahun |
| Tanpa kriteria | Keputusan manual | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-285

- [ ] Migration dua tabel berjalan.
- [ ] Batch dibuat dan daftar.
- [ ] Keputusan membutuhkan enrollment aktif.
- [ ] Graduate dengan kelas ditolak; promote tanpa kelas ditolak; kelas beda tahun ditolak.
- [ ] Keputusan duplikat `422`.
- [ ] Finalisasi menutup enrollment lama dan membuat baru / menandai lulus.
- [ ] Finalisasi gagal kapasitas tidak menyisakan perubahan.
- [ ] Finalisasi kedua `422`.
- [ ] Semua data school-scoped.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/promotions_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreatePromotionBatch` | Tersimpan + daftar |
| `TestBatchValidatesYears` | Tahun sama/terbalik `422` |
| `TestDecisionRequiresEnrollment` | `422` |
| `TestGraduateRejectsClass` | `422` |
| `TestPromoteRequiresClass` | `422` |
| `TestToClassMustBeInTargetYear` | `422` |
| `TestBatchWithoutTargetYear` | Promote `422`; graduate OK |
| `TestDuplicateDecision` | `422` |
| `TestFinalizePromotes` | Enrollment lama ditutup + baru dibuat |
| `TestFinalizeGraduates` | Status siswa graduated |
| `TestFinalizeRollsBackOnCapacity` | Tidak ada perubahan |
| `TestFinalizeTwice` | `422` |
| `TestFinalizeEmptyBatch` | `422` |
| `TestBatchIsSchoolScoped` | `404` |
| `TestManagePromotionsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Kriteria otomatis, remedial, makeup, conditional, approval, override, sertifikat, upacara, komunikasi, rollover penuh, snapshot, audit, alumni, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_14_004700_people_create_promotion_batches_table.go`
- `modules/people/database/migrations/2026_12_14_004710_people_create_promotion_decisions_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/promotion_batch.go`
- `modules/people/models/promotion_decision.go`
- `modules/people/promotions.go`
- `modules/people/promotions_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Kriteria promosi/kelulusan | **`Belum ditetapkan`** | `promotions_graduation` v2 |
| Remedial/makeup/conditional | **`Belum ditetapkan`** | `promotions_graduation` v2 |
| Rekomendasi dan approval | **`Belum ditetapkan`** | `promotions_graduation` v2 |
| Override | **`Belum ditetapkan`** | `promotions_graduation` v2 |
| Sertifikat dan verifikasi | **`Belum ditetapkan`** | `certificates_awards` |
| Komunikasi siswa/orang tua | **`Belum ditetapkan`** | `notifications` v2 |
| Rollover penuh | **`Belum ditetapkan`** | `promotions_graduation` v2 |
| Snapshot dan audit | **`Belum ditetapkan`** | `audit_logs` |
| Alumni transition | **`Belum ditetapkan`** | `alumni` |
| UI/form | **`Belum ditetapkan`** | `school_admin_portal` |
