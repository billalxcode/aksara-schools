---
title: "Student Admissions Implementation"
feature: "student_admissions"
slug: "student_admissions"
version: "v1"
status: "draft"
created_at: "2026-12-13T17:00:00Z"
updated_at: "2026-12-13T17:00:00Z"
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
  - student_management
  - enrollment
  - guardian_management
  - file_documents
  - payments
  - notifications
  - workflows_automation
dependencies:
  - multi_tenancy
  - student_management
  - guardian_management
  - file_documents
tags:
  - admissions
  - registration
  - applicants
  - documents
  - approval
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama student_admissions: periode pendaftaran per tahun+grade dengan kapasitas, aplikasi siswa/wali dengan nomor aplikasi, status machine, cek kapasitas, permission + policy, kriteria, dan rencana test backend untuk AKSAR-199 sampai AKSAR-202. Form publik dan dokumen ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Student Admissions — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/student_admissions/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-199 sampai AKSAR-202. Slice pertama: **periode pendaftaran + aplikasi + status machine + kapasitas**. Form publik, dokumen, pembayaran, dan konversi ke siswa tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `admission_periods` per sekolah, tahun ajaran, dan grade.
2. Tabel `admission_applications` dengan data siswa/wali inti.
3. Nomor aplikasi per sekolah+tahun dibuat setelah insert (`ADM-<tahun>-<id>`).
4. Status machine dengan transisi terbatas.
5. Cek kapasitas saat status `accepted`.
6. Permission `people.admissions.manage` + policy.
7. Test periode, aplikasi, transisi, kapasitas, filter, isolasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Form publik, tenant resolution form, anti-spam, draft resume, akun applicant, verifikasi email/telepon wali.
- Dokumen pendaftaran, upload, verifikasi, re-upload, consent.
- Registration fee, waiver, payment, acceptance fee, refund.
- Interview/test/scoring/ranking, reviewer assignment, multi-step approval.
- Sibling/staff preference, lottery, scholarship admission.
- Offer letter, deadline, acceptance fee, conversion ke `students`/enrollment.
- Waitlist promotion otomatis.
- Duplicate matching application/student.
- Inquiry/CRM, referral tracking, komunikasi status, appeal.
- Audit dan retensi.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/student_admissions/v1.md` | Model, periode, kapasitas, field, dokumen, seleksi, biaya, status machine, keamanan |
| `.caches/brainstromings/student_management/implementation-v1.md` | Profile siswa dan konversi nanti |
| `.caches/brainstromings/classes_sections/implementation-v1.md` | Kelas dan kapasitas |
| `.caches/brainstromings/file_documents/implementation-v1.md` | Dokumen pendaftaran |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `validation.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-199 | Spesifikasi ini | Dikerjakan |
| AKSAR-200 | Tabel, model, API, status machine, permission, policy, test dasar | Menunggu AKSAR-199 |
| AKSAR-201 | Test matrix kapasitas/transisi/filter/isolasi, check proyek | Menunggu AKSAR-200 |
| AKSAR-202 | Review kesiapan, risiko, readback | Menunggu AKSAR-201 |
| Fase lanjutan | Form publik, dokumen, biaya, seleksi, offer, enrollment, waitlist, komunikasi, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Periode pendaftaran | `admission_periods` | `people` |
| F2 | Aplikasi | `admission_applications` | `people` |
| F3 | Nomor aplikasi | `SubmitApplication` | `people` |
| F4 | Status machine | `SetApplicationStatus` | `people` |
| F5 | Cek kapasitas | `SetApplicationStatus` | `people` |
| F6 | Permission + policy | `people.admissions.manage`, `policies.ManageAdmissions` | `people` |
| F7 | Isolasi sekolah | `school_id` context | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola periode dan aplikasi bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Reviewer `Belum ditetapkan`. |
| Parent/applicant | Form publik dan akun `Belum ditetapkan`. |
| Finance | Registration fee `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.admissions.manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `admission_periods`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `academic_year_id` | bigint | FK `academic_years(id)` cascade |
| `grade_level_id` | bigint | FK `grade_levels(id)` restrict |
| `name` | varchar(100) | NOT NULL |
| `opens_at` | timestamp UTC | NOT NULL |
| `closes_at` | timestamp UTC | NOT NULL |
| `capacity` | integer | NOT NULL |
| `status` | varchar(20) | CHECK (`open`, `closed`, `archived`), DEFAULT `open` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, academic_year_id`, `school_id, status`, `grade_level_id`.

### 6.2 `admission_applications`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `admission_period_id` | bigint | FK `admission_periods(id)` cascade |
| `application_number` | varchar(30) | NULLABLE |
| `student_name` | varchar(150) | NOT NULL |
| `gender` | varchar(10) | CHECK (`male`, `female`) |
| `date_of_birth` | date | NOT NULL |
| `guardian_name` | varchar(150) | NOT NULL |
| `guardian_email` | varchar(150) | NOT NULL |
| `guardian_phone` | varchar(30) | NOT NULL |
| `address` | text | NULLABLE |
| `previous_school` | varchar(150) | NULLABLE |
| `status` | varchar(30) | CHECK (status machine), DEFAULT `draft` |
| `submitted_at` | timestamp UTC | NULLABLE |
| `decided_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (school_id, application_number) WHERE application_number IS NOT NULL`, `admission_period_id, status`, `school_id, status`.

### 6.3 Status

**DEFAULT TEKNIS:** `draft`, `submitted`, `documents_pending`, `verification`, `waitlisted`, `accepted`, `rejected`, `offered`, `offer_accepted`, `offer_declined`, `enrolled`, `withdrawn`, `expired`, `archived`.

Transisi yang diizinkan pada fase ini:

| Dari | Ke |
| --- | --- |
| `draft` | `submitted`, `withdrawn` |
| `submitted` | `documents_pending`, `verification`, `rejected`, `withdrawn` |
| `documents_pending` | `verification`, `rejected`, `withdrawn` |
| `verification` | `waitlisted`, `accepted`, `rejected`, `withdrawn` |
| `waitlisted` | `accepted`, `rejected`, `withdrawn` |
| `accepted` | `offered`, `withdrawn` |
| `offered` | `offer_accepted`, `offer_declined`, `expired`, `withdrawn` |
| `offer_accepted` | `enrolled`, `withdrawn` |
| `offer_declined`, `rejected`, `enrolled`, `withdrawn`, `expired` | `archived` |

Transisi lain `422`.

### 6.4 Model

- `people/models.AdmissionPeriod`
- `people/models.AdmissionApplication` dengan enum `ApplicationStatus`, relasi `Period`.

## 7. API pendaftaran

File: `modules/people/admissions.go`.

```go
type AdmissionPeriodInput struct {
	AcademicYearID int64
	GradeLevelID   int64
	Name           string
	OpensAt        time.Time
	ClosesAt       time.Time
	Capacity       int
}

type ApplicationInput struct {
	StudentName    string
	Gender         models.Gender
	DateOfBirth    date.Date
	GuardianName   string
	GuardianEmail  string
	GuardianPhone  string
	Address        string
	PreviousSchool string
}

func CreateAdmissionPeriod(ctx context.Context, in AdmissionPeriodInput) (*models.AdmissionPeriod, error)
func AdmissionPeriods(ctx context.Context) ([]models.AdmissionPeriod, error)
func SubmitApplication(ctx context.Context, periodID int64, in ApplicationInput) (*models.AdmissionApplication, error)
func SetApplicationStatus(ctx context.Context, applicationID int64, status models.ApplicationStatus) (*models.AdmissionApplication, error)
func Applications(ctx context.Context, periodID int64, status models.ApplicationStatus) ([]models.AdmissionApplication, error)
```

Aturan:

1. Sekolah dari context.
2. Periode: nama 1–100; tahun ajaran dan grade sekolah context → `404`; `closes_at` setelah `opens_at`; kapasitas 1–1000.
3. Aplikasi: periode sekolah context → `404`; periode `open`; waktu sekarang di antara `opens_at` dan `closes_at` → selain itu `422`.
4. Validasi siswa: nama 1–150, gender valid, tanggal lahir tidak masa depan.
5. Validasi wali: nama 1–150, email valid, telepon pola `^[0-9 +()-]+$` maks 30, alamat maks 500, sekolah asal maks 150.
6. Nomor aplikasi dibuat setelah insert: `ADM-<academic year first year>-<id padded 6>`; unik per sekolah.
7. Status awal `draft`; aplikasi dapat langsung diajukan dengan transisi `submitted` lewat `SetApplicationStatus`.
8. `SetApplicationStatus`: transisi tabel; `accepted` hanya bila jumlah aplikasi `accepted` + `offered` + `offer_accepted` + `enrolled` pada periode < kapasitas; selain itu `422`.
9. `submitted_at` diisi saat pertama masuk `submitted`; `decided_at` saat `accepted`/`rejected`/`waitlisted`.
10. `Applications` filter periode/status opsional, school-scoped, urut terbaru.
11. Tidak ada form publik; aplikasi dibuat oleh admin pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ManageAdmissions(school *platformmodels.School) auth.Ability[appmodels.User]
```

- Wajib `people.admissions.manage`.
- Sekolah context harus sama.
- Default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Periode dan aplikasi selalu sekolah context.
- Tahun ajaran dan grade lintas sekolah ditolak.
- Nomor aplikasi unik per sekolah.
- PII wali disimpan minimal; akses school-scoped.
- Form publik, anti-spam, verifikasi email/telepon `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran PII anak | Context + FK + test |
| Over-capacity | Kelas penuh | Cek kapasitas + test |
| Nomor aplikasi bentrok | Ambiguitas | Partial unique + update dalam alur |
| Status liar | Data tidak konsisten | Transition map + test |
| Duplicate application | Data ganda | Matching `Belum ditetapkan` |
| Tanpa dokumen | Verifikasi lemah | Fase dokumen |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-200

- [ ] Migration dua tabel berjalan.
- [ ] Periode dibuat dengan validasi tahun/grade/kapasitas/waktu.
- [ ] Aplikasi dibuat dengan nomor dan field tervalidasi.
- [ ] Di luar periode `422`.
- [ ] Transisi valid berjalan; transisi invalid `422`.
- [ ] Kapasitas penuh menolak `accepted` `422`.
- [ ] `submitted_at`/`decided_at` terisi pada transisi yang tepat.
- [ ] Filter aplikasi bekerja dan school-scoped.
- [ ] Policy allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/admissions_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreateAdmissionPeriod` | Tersimpan + daftar |
| `TestAdmissionPeriodValidates` | Nama, waktu, kapasitas |
| `TestAdmissionPeriodYearIsSchoolScoped` | `404` |
| `TestSubmitApplication` | Nomor, status draft, field |
| `TestSubmitApplicationValidates` | Field wajib/format |
| `TestSubmitOutsidePeriod` | `422` |
| `TestSubmitForAnotherSchoolPeriod` | `404` |
| `TestSetApplicationStatus` | Transisi dan timestamp |
| `TestInvalidTransition` | `422` |
| `TestCapacityFullRejectsAccepted` | `422` |
| `TestApplicationsFilters` | Periode/status |
| `TestApplicationsAreSchoolScoped` | A vs B |
| `TestManageAdmissionsPolicy` | Allow/deny/other school |

### 12.2 Test yang tidak dijalankan

- Form publik, akun applicant, verifikasi wali, dokumen, biaya, seleksi, interview/test, offer, enrollment, waitlist promotion, duplicate matching, komunikasi, audit, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_13_003000_people_create_admission_periods_table.go`
- `modules/people/database/migrations/2026_12_13_003010_people_create_admission_applications_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/admission_period.go`
- `modules/people/models/admission_application.go`
- `modules/people/admissions.go`
- `modules/people/admissions_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Model seleksi (test/interview/lottery/preference) | **`Belum ditetapkan`** | `student_admissions` v2 |
| Form publik, tenant resolution, anti-spam | **`Belum ditetapkan`** | `student_admissions` v2 |
| Akun applicant dan verifikasi wali | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Dokumen wajib dan verifikasi | **`Belum ditetapkan`** | `file_documents` |
| Registration fee/waiver/refund | **`Belum ditetapkan`** | `student_fees_invoices` + `payments` |
| Reviewers, scoring, approval | **`Belum ditetapkan`** | `student_admissions` v2 |
| Offer, deadline, acceptance | **`Belum ditetapkan`** | `student_admissions` v2 |
| Konversi ke siswa/enrollment | **`Belum ditetapkan`** | `enrollment` |
| Waitlist promotion | **`Belum ditetapkan`** | `student_admissions` v2 |
| Duplicate matching | **`Belum ditetapkan`** | `student_admissions` v2 |
| Komunikasi status | **`Belum ditetapkan`** | `notifications` v2 |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
