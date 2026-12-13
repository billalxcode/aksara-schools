---
title: "Counseling Implementation"
feature: "counseling"
slug: "counseling"
version: "v1"
status: "draft"
created_at: "2026-12-14T12:00:00Z"
updated_at: "2026-12-14T12:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - counselor
  - school_admin
  - teacher
  - student
  - parent
  - principal
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - student_discipline
  - student_health
  - guardian_management
  - calendar
  - notifications
  - data_privacy
dependencies:
  - student_management
  - guardian_management
  - roles_permissions
  - calendar
tags:
  - counseling
  - guidance
  - referrals
  - confidentiality
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama counseling: kasus konseling per siswa dengan kategori/urgensi/status, sesi konseling dengan catatan sensitif dan penyelesaian, penutupan kasus, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-294 sampai AKSAR-297. Referral, appointment, consent, safeguarding, dan laporan ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Counseling Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `counseling_cases` dan `counseling_sessions` di modul `wellbeing`.
2. Kasus per siswa dengan kategori, urgensi, status, tanggal buka/tutup, ringkasan sensitif.
3. Sesi per kasus dengan konselor, jadwal, catatan sensitif, status dan waktu pelaksanaan.
4. API buat kasus, daftar/detail, tambah sesi, selesaikan sesi, daftar sesi, tutup kasus.
5. Permission `wellbeing.counseling.view`/`manage` + policy.
6. Test validasi, isolasi, sesi, penutupan, dan policy.

Fase ini sengaja **tidak** membangun:

- Referral dari siswa/orang tua/guru/staf dan intake form.
- Appointment booking, slot, reminder, reschedule, no-show, kalender.
- Consent, sharing, parent notification, confidentiality level eksplisit.
- Emergency/safeguarding escalation, mandatory reporting, external referral.
- Tujuan konseling, follow-up task, outcome, riwayat episode, reopen.
- Attachment dan integrasi akademik/karier/disiplin/kesehatan.
- Laporan agregat dan dashboard.
- Koreksi catatan, audit akses, retensi, legal hold, penghapusan.
- Akses siswa/orang tua.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/counseling/v1.md` | Tipe konseling, referral, kerahasiaan/consent, appointment, sesi/kasus, emergency, laporan, retensi |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Konselor |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-294 | Spesifikasi ini | Dikerjakan |
| AKSAR-295 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-294 |
| AKSAR-296 | Test matrix validasi/isolasi/sesi/penutupan, check proyek | Menunggu AKSAR-295 |
| AKSAR-297 | Review kesiapan, risiko, readback | Menunggu AKSAR-296 |
| Lanjutan | Referral, appointment, consent, safeguarding, follow-up, attachment, laporan, audit, retensi, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Kasus konseling | `counseling_cases` | `wellbeing` |
| F2 | Sesi konseling | `counseling_sessions` | `wellbeing` |
| F3 | Buat/daftar/detail kasus | `CreateCase`, `Cases`, `Case` | `wellbeing` |
| F4 | Sesi | `AddSession`, `CompleteSession`, `CaseSessions` | `wellbeing` |
| F5 | Tutup kasus | `CloseCase` | `wellbeing` |
| F6 | Permission + policy | `ViewCounseling`/`ManageCounseling` | `wellbeing` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Konselor | Mengelola kasus/sesi bila role memiliki permission. |
| `school_admin` | Akses terbatas sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Hanya ringkasan yang diizinkan `Belum ditetapkan`. |
| Siswa/orang tua | Tidak ada akses pada fase ini. |
| Principal | Escalation `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Data sangat sensitif: akses hanya melalui permission khusus.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `counseling_cases`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `counselor_id` | bigint | NULLABLE FK `teachers(id)` null on delete |
| `category` | varchar(30) | CHECK (sembilan kategori) |
| `urgency` | varchar(20) | CHECK (`low`, `normal`, `high`, `critical`), DEFAULT `normal` |
| `status` | varchar(20) | CHECK (`open`, `active`, `closed`, `referred`), DEFAULT `open` |
| `opened_on` | date | NOT NULL |
| `closed_on` | date | NULLABLE |
| `summary` | text | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, student_id`, `counselor_id`.

### 6.2 `counseling_sessions`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `case_id` | bigint | FK `counseling_cases(id)` cascade |
| `counselor_id` | bigint | NULLABLE FK `teachers(id)` null on delete |
| `scheduled_at` | timestamp UTC | NULLABLE |
| `held_at` | timestamp UTC | NULLABLE |
| `notes` | text | NULLABLE |
| `status` | varchar(20) | CHECK (`scheduled`, `completed`, `cancelled`, `no_show`), DEFAULT `scheduled` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `case_id`.

### 6.3 Model

- `wellbeing/models.CounselingCase` dengan enum `CounselingCategory`, `CounselingUrgency`, `CounselingStatus`, relasi `Student`, `Counselor`, `Sessions`.
- `wellbeing/models.CounselingSession` dengan enum `SessionStatus`, relasi `Case`, `Counselor`.

## 7. API

File: `modules/wellbeing/counseling.go`.

```go
type CaseInput struct {
	StudentID   int64
	CounselorID *int64
	Category    models.CounselingCategory
	Urgency     models.CounselingUrgency
	Summary     string
}

type SessionInput struct {
	CounselorID *int64
	ScheduledAt *time.Time
	Notes       string
}

func CreateCase(ctx context.Context, in CaseInput) (*models.CounselingCase, error)
func Cases(ctx context.Context, studentID int64) ([]models.CounselingCase, error)
func Case(ctx context.Context, id int64) (*models.CounselingCase, error)
func AddSession(ctx context.Context, caseID int64, in SessionInput) (*models.CounselingSession, error)
func CompleteSession(ctx context.Context, sessionID int64, notes string) (*models.CounselingSession, error)
func CaseSessions(ctx context.Context, caseID int64) ([]models.CounselingSession, error)
func CloseCase(ctx context.Context, caseID int64, summary string) (*models.CounselingCase, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Kasus: siswa sekolah context → `404`; konselor bila ada harus guru sekolah context dan aktif → `404`/`422`; kategori default **DEFAULT TEKNIS** `personal` dan harus valid; urgensi default `normal`; ringkasan maks 5000; status `open`; `opened_on` hari ini.
3. `Cases(studentID)`: siswa `0` = semua; urut terbaru.
4. `Case(id)` school-scoped → `404`.
5. Sesi: kasus school-scoped → `404`; konselor bila ada tervalidasi; jadwal opsional UTC; catatan maks 5000; status `scheduled`.
6. `CompleteSession`: sesi school-scoped → `404`; hanya `scheduled`; catatan maks 5000; `held_at` sekarang, status `completed`; kedua `422`.
7. `CaseSessions`: kasus school-scoped; urut id.
8. `CloseCase`: kasus `open`/`active`; ringkasan maks 5000; status `closed`, `closed_on` hari ini; kedua `422`.
9. Catatan konseling tidak pernah masuk log/error/export pada fase ini.

## 8. Policy

File: `policies/school.go`.

```go
func ViewCounseling(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageCounseling(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `wellbeing.counseling.view`; manage wajib `wellbeing.counseling.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Kasus dan sesi selalu sekolah context.
- Siswa/konselor lintas sekolah ditolak.
- Catatan sensitif tidak dibagikan otomatis ke guru/orang tua.
- Consent, parent access, dan safeguarding `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data sensitif | Context + FK + test |
| Catatan bocor | Pelanggaran privasi | Permission khusus; fitur sharing ditunda |
| Konselor nonaktif | Kasus salah | Status check |
| Tanpa consent | Pelanggaran | `Belum ditetapkan` |
| Tanpa safeguarding | Risiko keselamatan | `Belum ditetapkan`; protokol wajib sebelum produksi |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-295

- [ ] Migration dua tabel berjalan.
- [ ] Kasus dibuat dengan siswa dan konselor tervalidasi.
- [ ] Kategori/urgensi invalid `422`.
- [ ] Sesi ditambahkan dan diselesaikan dengan metadata; kedua `422`.
- [ ] Kasus ditutup; kedua `422`.
- [ ] Relasi sekolah lain `404`.
- [ ] Daftar kasus/sesi ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `wellbeing`

File: `modules/wellbeing/counseling_test.go`, package `wellbeing_test`.

| Test | Isi |
| --- | --- |
| `TestCreateCase` | Tersimpan + daftar |
| `TestCaseValidates` | Kategori/urgensi/ringkasan |
| `TestCaseIsSchoolScoped` | `404` |
| `TestCounselorIsSchoolScoped` | `404` |
| `TestAddSession` | Tersimpan |
| `TestCompleteSession` | Metadata; kedua `422` |
| `TestSessionValidates` | Catatan panjang |
| `TestSessionIsSchoolScoped` | `404` |
| `TestCaseSessions` | Urut + isolasi |
| `TestCloseCase` | Closed + tanggal; kedua `422` |
| `TestViewCounselingPolicy` | Allow/deny |
| `TestManageCounselingPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Referral, appointment, reminder, consent, sharing, parent notification, safeguarding, mandatory reporting, goals, follow-up, attachment, laporan, koreksi, audit, retensi, akses siswa/orang tua, UI.

## 13. Rencana implementasi file

- `modules/wellbeing/database/migrations/2026_12_14_004900_wellbeing_create_counseling_cases_table.go`
- `modules/wellbeing/database/migrations/2026_12_14_004910_wellbeing_create_counseling_sessions_table.go`
- `modules/wellbeing/database/migrations/migrations.go`
- `modules/wellbeing/models/counseling_case.go`
- `modules/wellbeing/models/counseling_session.go`
- `modules/wellbeing/counseling.go`
- `modules/wellbeing/counseling_test.go`
- `modules/wellbeing/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Referral sources dan intake | **`Belum ditetapkan`** | `counseling` v2 |
| Confidentiality level dan sharing | **`Belum ditetapkan`** | `data_privacy` |
| Consent dan parent notification | **`Belum ditetapkan`** | `counseling` v2 |
| Appointment booking dan reminder | **`Belum ditetapkan`** | `calendar` |
| Safeguarding/emergency/mandatory reporting | **`Belum ditetapkan`** | `security_compliance` |
| Goals, follow-up, outcome, reopen | **`Belum ditetapkan`** | `counseling` v2 |
| Integrasi akademik/karier/disiplin/kesehatan | **`Belum ditetapkan`** | `counseling` v2 |
| Attachment | **`Belum ditetapkan`** | `file_documents` |
| Laporan agregat | **`Belum ditetapkan`** | `reporting_analytics` |
| Koreksi, audit, retensi, legal hold | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| Akses siswa/orang tua | **`Belum ditetapkan`** | `parent_portal` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
