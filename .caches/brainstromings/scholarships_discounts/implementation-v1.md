---
title: "Scholarships & Discounts Implementation"
feature: "scholarships_discounts"
slug: "scholarships_discounts"
version: "v1"
status: "draft"
created_at: "2026-12-15T03:00:00Z"
updated_at: "2026-12-15T03:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, finance, registrar, teacher, student, parent, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [student_fees_invoices, payments, student_management, student_admissions, reporting_analytics]
dependencies: [student_fees_invoices, academic_year_terms]
tags: [scholarships, discounts, financial-aid, concessions]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama scholarships_discounts: program beasiswa/diskon per sekolah dengan persentase atau nominal, pemberian ke siswa, pengakhiran/pencabutan, daftar per siswa, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-389 sampai AKSAR-392. Aplikasi, verifikasi, approval, pembaruan, integrasi invoice, dan budget ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Scholarships & Discounts Implementation Specification v1

## 1. Ringkasan

Fase ini membangun backend beasiswa/diskon per sekolah:

1. Tabel `scholarship_programs` dan `scholarship_awards` di modul `finance`.
2. Program dengan kode unik, tipe, dan tepat satu nilai (persentase atau nominal).
3. Pemberian program ke siswa dengan tahun ajaran opsional dan catatan.
4. Pengakhiran atau pencabutan pemberian aktif.
5. Daftar program dan pemberian per siswa.
6. Permission `finance.scholarships.view`/`manage` + policy.
7. Test validasi, duplikasi aktif, isolasi, pengakhiran, re-award, dan policy.

Tidak dibangun: aplikasi, formulir, dokumen, verifikasi, approval komite, kondisi, renewal, suspensi, budget pool, stacking, cap, integrasi invoice/payment, credit note, refund, reversal, reprint/reissue, laporan, audit, retensi, UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/scholarships_discounts/v1.md` | Tipe, eligibility, aplikasi/verifikasi/approval/renewal, amount/scope/stacking/caps/period, koreksi/revocation/invoice, laporan, permission, retensi, budget, sumber, privasi |
| `.caches/brainstromings/student_fees_invoices/implementation-v1.md` | Invoice |
| `.caches/brainstromings/payments/implementation-v1.md` | Pembayaran |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-389 | Spesifikasi ini | Dikerjakan |
| AKSAR-390 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-389 |
| AKSAR-391 | Test matrix validasi/duplikasi/isolasi/end, check proyek | Menunggu AKSAR-390 |
| AKSAR-392 | Review kesiapan, risiko, readback | Menunggu AKSAR-391 |
| Lanjutan | Aplikasi, verifikasi, approval, renewal, budget, stacking, integrasi invoice, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Program | `scholarship_programs` | `finance` |
| F2 | Pemberian | `scholarship_awards` | `finance` |
| F3 | Buat/daftar program | `CreateScholarshipProgram`, `ScholarshipPrograms` | `finance` |
| F4 | Beri | `AwardScholarship` | `finance` |
| F5 | Akhiri/cabut | `EndScholarship` | `finance` |
| F6 | Daftar per siswa | `StudentScholarships` | `finance` |
| F7 | Permission + policy | `ViewScholarships`/`ManageScholarships` | `finance` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola program/pemberian bila role memiliki permission. |
| Finance | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Teacher/registrar | Verifikasi `Belum ditetapkan`. |
| Siswa/orang tua | Melihat pemberian sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `finance.scholarships.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `scholarship_programs`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `type` | varchar(20) | CHECK (`scholarship`, `discount`, `waiver`) |
| `percentage` | decimal(5,2) | NULLABLE |
| `amount` | decimal(12,2) | NULLABLE |
| `is_active` | boolean | NOT NULL DEFAULT true |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`, CHECK tepat satu dari `percentage`/`amount`.

### 6.2 `scholarship_awards`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `program_id` | bigint | FK `scholarship_programs(id)` restrict |
| `student_id` | bigint | FK `students(id)` cascade |
| `academic_year_id` | bigint | NULLABLE FK `academic_years(id)` null on delete |
| `awarded_on` | date | NOT NULL |
| `ended_on` | date | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `ended`, `revoked`), DEFAULT `active` |
| `note` | varchar(255) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (program_id, student_id) WHERE ended_on IS NULL`, `school_id, student_id`.

**DEFAULT TEKNIS:** satu pemberian aktif per program+siswa; pemberian yang berakhir dapat diberikan lagi.

### 6.3 Model

`finance/models.ScholarshipProgram` dengan enum `ScholarshipType`, `ScholarshipAward` dengan enum `AwardStatus`, relasi `Program`, `Student`, `AcademicYear`.

## 7. API

File: `modules/finance/scholarships.go`.

```go
type ScholarshipProgramInput struct {
	Code       string
	Name       string
	Type       models.ScholarshipType
	Percentage *numeric.Decimal
	Amount     *numeric.Decimal
}

type AwardInput struct {
	ProgramID      int64
	StudentID      int64
	AcademicYearID *int64
	AwardedOn      date.Date
	Note           string
}

func CreateScholarshipProgram(ctx context.Context, in ScholarshipProgramInput) (*models.ScholarshipProgram, error)
func ScholarshipPrograms(ctx context.Context) ([]models.ScholarshipProgram, error)
func AwardScholarship(ctx context.Context, in AwardInput) (*models.ScholarshipAward, error)
func EndScholarship(ctx context.Context, awardID int64, endedOn date.Date, status models.AwardStatus) (*models.ScholarshipAward, error)
func StudentScholarships(ctx context.Context, studentID int64) ([]models.ScholarshipAward, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Program: kode pola `^[a-z][a-z0-9_]*$` maks 30 unik → `422`; nama 1–100; tipe default **DEFAULT TEKNIS** `scholarship` dan valid; tepat satu dari persentase/nominal → `422`; persentase 0.01–100; nominal > 0 dan ≤ 999999999.99.
3. Pemberian: program dan siswa school-scoped → `404`; tahun bila ada school-scoped → `404`; `awarded_on` default hari ini dan tidak masa depan → `422`; catatan maks 255; duplikat aktif → `422`.
4. `EndScholarship`: baris school-scoped → `404`; harus aktif → `422`; status tujuan harus `ended` atau `revoked` → `422`; `ended_on` default hari ini, tidak sebelum `awarded_on` → `422`.
5. `StudentScholarships`: siswa school-scoped → `404`; urut terbaru.
6. Integrasi ke invoice, stacking, cap, dan budget **`Belum ditetapkan`**.

## 8. Policy

File: `policies/school.go`.

```go
func ViewScholarships(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageScholarships(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `finance.scholarships.view`; manage wajib `finance.scholarships.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Program dan pemberian selalu sekolah context.
- Siswa/tahun lintas sekolah ditolak.
- Data need-based (income, family, dokumen) belum ada; bila ditambahkan wajib permission field-level dan retensi khusus.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data beasiswa | Context + FK + test |
| Pemberian ganda aktif | Data ganda | Partial unique + test |
| Nilai ganda persen + nominal | Ambiguitas | CHECK + validasi |
| Pengakhiran ganda | Status tidak konsisten | Status check |
| Tanpa integrasi invoice | Diskon tidak diterapkan | `Belum ditetapkan` |
| Tanpa budget | Over-award | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-390

- [ ] Migration dua tabel berjalan.
- [ ] Program dibuat; duplikat `422`; persen/nominal divalidasi.
- [ ] Pemberian menyimpan program/siswa/tahun/tanggal.
- [ ] Pemberian aktif kedua `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] Pengakhiran mengisi tanggal/status; kedua `422`.
- [ ] Re-award setelah berakhir diperbolehkan.
- [ ] Daftar per siswa ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `finance`

File: `modules/finance/scholarships_test.go`, package `finance_test`.

| Test | Isi |
| --- | --- |
| `TestCreateScholarshipProgram` | Tersimpan + daftar |
| `TestProgramValidates` | Kode/nama/tipe/persen/nominal |
| `TestProgramRequiresExactlyOneValue` | `422` untuk keduanya/kosong |
| `TestProgramDuplicate` | `422` |
| `TestAwardScholarship` | Tersimpan + tahun |
| `TestAwardValidates` | Tanggal/catatan |
| `TestAwardDuplicateActive` | `422` |
| `TestAwardRelationsAreSchoolScoped` | `404` program/siswa/tahun |
| `TestEndScholarship` | Ended; kedua `422`; status invalid `422`; tanggal invalid `422` |
| `TestReawardAfterEnd` | Diizinkan |
| `TestStudentScholarships` | Daftar ter-scope |
| `TestViewScholarshipsPolicy` | Allow/deny |
| `TestManageScholarshipsPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Aplikasi, verifikasi, approval, renewal, kondisi, suspensi, budget, stacking, cap, integrasi invoice/payment, credit note, refund, reversal, reprint/reissue, laporan, audit, retensi, UI.

## 13. Rencana implementasi file

- `modules/finance/database/migrations/2026_12_15_006400_finance_create_scholarship_programs_table.go`
- `modules/finance/database/migrations/2026_12_15_006410_finance_create_scholarship_awards_table.go`
- `modules/finance/database/migrations/migrations.go`
- `modules/finance/models/scholarship_program.go`
- `modules/finance/models/scholarship_award.go`
- `modules/finance/scholarships.go`
- `modules/finance/scholarships_test.go`
- `modules/finance/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe beasiswa/diskon final | **`Belum ditetapkan`** | `scholarships_discounts` v2 |
| Eligibility dan aplikasi | **`Belum ditetapkan`** | `scholarships_discounts` v2 |
| Verifikasi dan approval | **`Belum ditetapkan`** | `scholarships_discounts` v2 |
| Renewal, kondisi, suspensi | **`Belum ditetapkan`** | `scholarships_discounts` v2 |
| Stacking, prioritas, cap | **`Belum ditetapkan`** | `scholarships_discounts` v2 |
| Integrasi invoice dan pembayaran | **`Belum ditetapkan`** | `student_fees_invoices` + `payments` |
| Budget pool dan donor | **`Belum ditetapkan`** | `scholarships_discounts` v2 |
| Dokumen dan data need-based | **`Belum ditetapkan`** | `data_privacy` |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
