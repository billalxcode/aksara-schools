---
title: "Enrollment Implementation"
feature: "enrollment"
slug: "enrollment"
version: "v1"
status: "draft"
created_at: "2026-12-13T18:00:00Z"
updated_at: "2026-12-13T18:00:00Z"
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
  - teacher
  - parent
  - student
  - finance
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - student_admissions
  - student_management
  - classes_sections
  - academic_year_terms
  - student_fees_invoices
  - promotions_graduation
dependencies:
  - student_management
  - classes_sections
  - academic_year_terms
tags:
  - enrollment
  - registration
  - transfer
  - history
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama enrollment: baris enrollment per siswa+tahun dengan kelas, tipe, status, tanggal mulai/selesai, partial unique aktif, enroll/transfer/withdraw, cek kapasitas, permission + policy, kriteria, dan rencana test backend untuk AKSAR-204 sampai AKSAR-207. Approval, waitlist, finance, dan dokumen ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Enrollment Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `enrollments` per sekolah.
2. Satu enrollment aktif per siswa per tahun ajaran.
3. Cek kapasitas kelas sebelum menempatkan siswa.
4. API `EnrollStudent`, `TransferClass`, `WithdrawStudent`, `Enrollments`, `StudentEnrollments`.
5. Riwayat enrollment dipertahankan saat transfer/withdraw.
6. Permission `people.enrollments.manage` + policy.
7. Test kapasitas, duplikasi, transfer, withdraw, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Approval workflow, pending/approved/waitlisted transitions.
- Waitlist promotion.
- Prerequisite dokumen, wali, grade, fee hold, consent.
- Transfer antar sekolah dan transfer academic/finance records.
- Effective-date handling untuk attendance/grades/schedule/documents.
- Correction vs transfer vs cancellation vs rollback.
- Notifikasi, laporan, import/export.
- Re-enrollment dan rollover tahun ajaran.
- Audit dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/enrollment/v1.md` | Tipe, placement, effective date, kapasitas, transfer, withdrawal, prerequisite |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas dan kapasitas |
| `.caches/brainstromings/academic_year_terms/implementation-v1.md` | Tahun ajaran |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-204 | Spesifikasi ini | Dikerjakan |
| AKSAR-205 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-204 |
| AKSAR-206 | Test matrix kapasitas/transfer/withdraw/isolasi, check proyek | Menunggu AKSAR-205 |
| AKSAR-207 | Review kesiapan, risiko, readback | Menunggu AKSAR-206 |
| Lanjutan | Approval, waitlist, prerequisite, finance, dokumen, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Enrollment | `enrollments` | `people` |
| F2 | Enroll siswa | `people.EnrollStudent` | `people` |
| F3 | Transfer kelas | `people.TransferClass` | `people` |
| F4 | Withdraw | `people.WithdrawStudent` | `people` |
| F5 | Daftar enrollment | `people.Enrollments`, `StudentEnrollments` | `people` |
| F6 | Cek kapasitas | `EnrollStudent`, `TransferClass` | `people` |
| F7 | Permission + policy | `people.enrollments.manage`, `policies.ManageEnrollments` | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menempatkan siswa bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Melihat roster `Belum ditetapkan`. |
| Siswa/orang tua | `Belum ditetapkan`. |
| Finance | Fee hold `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.enrollments.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `enrollments`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `class_id` | bigint | FK `classes(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `type` | varchar(20) | CHECK (`new`, `returning`, `transfer_in`, `transfer_out`, `re_enrollment`, `special`) |
| `status` | varchar(20) | CHECK (`enrolled`, `transferred_out`, `withdrawn`, `completed`, `cancelled`) |
| `started_on` | date | NOT NULL |
| `ended_on` | date | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (student_id, academic_year_id) WHERE ended_on IS NULL` (partial, raw SQL).
- `class_id`, `school_id, student_id`.

**DEFAULT TEKNIS:**

- Status awal `enrolled`.
- Status yang dipakai slice: `enrolled`, `transferred_out`, `withdrawn`; `completed`/`cancelled` disiapkan.
- Tipe default `new`.
- Satu enrollment aktif per siswa per tahun ajaran.

### 6.2 Model

`people/models.Enrollment` dengan enum `EnrollmentType`, `EnrollmentStatus`, relasi `School`, `Student`, `Class`, `AcademicYear`.

## 7. API

File: `modules/people/enrollments.go`.

```go
type EnrollmentInput struct {
	Type      models.EnrollmentType
	StartedOn date.Date
}

func EnrollStudent(ctx context.Context, studentID, classID int64, in EnrollmentInput) (*models.Enrollment, error)
func TransferClass(ctx context.Context, enrollmentID, newClassID int64, effectiveOn date.Date) (*models.Enrollment, error)
func WithdrawStudent(ctx context.Context, enrollmentID int64, effectiveOn date.Date) (*models.Enrollment, error)
func Enrollments(ctx context.Context, classID int64) ([]models.Enrollment, error)
func StudentEnrollments(ctx context.Context, studentID int64) ([]models.Enrollment, error)
```

Aturan umum:

1. Sekolah dari context.
2. Siswa, kelas, dan enrollment selalu school-scoped; bukan milik context → `404`.
3. Tanggal tidak boleh zero; default **DEFAULT TEKNIS** tanggal hari ini di timezone sekolah.
4. `Enrollments(classID)` hanya baris aktif (`ended_on IS NULL`) untuk kelas itu; `StudentEnrollments` seluruh riwayat terbaru dulu.

`EnrollStudent`:

1. Tipe default `new`; harus valid.
2. Cek kapasitas: jumlah enrollment aktif kelas < `classes.capacity`; penuh → `422`.
3. Cek konflik: siswa belum punya enrollment aktif pada tahun ajaran kelas itu → `422`.
4. `academic_year_id` diambil dari kelas.
5. Status `enrolled`.

`TransferClass`:

1. Enrollment lama harus aktif; selain itu `422`.
2. Kelas baru harus sekolah context dan tahun ajaran sama dengan kelas lama; beda tahun → `422`.
3. Cek kapasitas kelas baru.
4. Dalam satu transaksi: enrollment lama `ended_on = effectiveOn`, status `transferred_out`; enrollment baru `transfer_in`, `started_on = effectiveOn`, status `enrolled`.
5. `effectiveOn` tidak boleh sebelum `started_on` lama.
6. Riwayat lama tidak dihapus.

`WithdrawStudent`:

1. Enrollment aktif; selain itu `422`.
2. `ended_on = effectiveOn`, status `withdrawn`.
3. Withdraw kedua `422`.

## 8. Policy

File: `policies/school.go`.

```go
func ManageEnrollments(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `people.enrollments.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Enrollment selalu membawa sekolah context dan FK sekolah yang sama.
- Kelas/siswa lintas sekolah ditolak.
- Tidak ada data finance/dokumen pada fase ini.
- Kapasitas dicek sebelum insert; race tetap mungkin tanpa row lock → dicatat sebagai risiko.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran | Scoped + FK + test |
| Over-capacity | Kelas penuh | Cek kapasitas + test; row lock `Belum ditetapkan` |
| Enrollment ganda | Data ganda | Partial unique + test |
| Transfer menghapus riwayat | History hilang | Baris lama diakhiri + test |
| Race kapasitas | Overfill | Dicatat; transaksi serializable `Belum ditetapkan` |
| Tanpa approval | Penempatan salah | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-205

- [ ] Migration `enrollments` berjalan dengan partial unique aktif.
- [ ] Enroll sukses mengisi kelas, tahun, tipe, status, tanggal.
- [ ] Kapasitas penuh `422`.
- [ ] Enrollment aktif kedua pada tahun yang sama `422`.
- [ ] Siswa/kelas sekolah lain `404`.
- [ ] Transfer mengakhiri baris lama dan membuat baris baru; beda tahun `422`; kapasitas baru dicek.
- [ ] Withdraw mengisi `ended_on` + status; kedua `422`.
- [ ] Daftar kelas hanya aktif; riwayat siswa lengkap.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/enrollments_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestEnrollStudent` | Baris + tahun dari kelas |
| `TestEnrollRejectsFullClass` | `422` |
| `TestEnrollRejectsSecondActive` | `422` |
| `TestEnrollRejectsOtherSchoolStudent` | `404` |
| `TestEnrollRejectsOtherSchoolClass` | `404` |
| `TestEnrollValidates` | Tipe/tanggal |
| `TestTransferClass` | Baris lama ended/transferred, baris baru |
| `TestTransferRejectsOtherYear` | `422` |
| `TestTransferRejectsFullClass` | `422` |
| `TestTransferRejectsInactive` | `422` |
| `TestWithdrawStudent` | Status + tanggal; kedua `422` |
| `TestEnrollmentsListsActiveClass` | Hanya aktif |
| `TestStudentEnrollmentsListsHistory` | Semua baris |
| `TestManageEnrollmentsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Approval, waitlist, prerequisite, transfer antar sekolah, academic/finance record transfer, effective-date impact, correction/rollback, notifikasi, laporan, import/export, rollover, audit, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_13_003100_people_create_enrollments_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/enrollment.go`
- `modules/people/enrollments.go`
- `modules/people/enrollments_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Status machine dan approval | **`Belum ditetapkan`** | `enrollment` v2 |
| Waitlist promotion | **`Belum ditetapkan`** | `student_admissions` + `enrollment` |
| Prerequisite enrollment | **`Belum ditetapkan`** | `enrollment` v2 |
| Effective date policy | **`Belum ditetapkan`** | `enrollment` v2 |
| Transfer antar sekolah + record akademik/finance | **`Belum ditetapkan`** | `enrollment` v2 |
| Withdrawal approval, reactivation, refund | **`Belum ditetapkan`** | `enrollment` v2 + `student_fees_invoices` |
| Concurrency kapasitas | **`Belum ditetapkan`** | `performance_scalability` |
| Notifikasi enrollment | **`Belum ditetapkan`** | `notifications` v2 |
| Laporan dan import/export | **`Belum ditetapkan`** | `data_import_export` |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
