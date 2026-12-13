---
title: "Student Health Implementation"
feature: "student_health"
slug: "student_health"
version: "v1"
status: "draft"
created_at: "2026-12-14T13:00:00Z"
updated_at: "2026-12-14T13:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - nurse
  - school_admin
  - teacher
  - student
  - parent
  - staff
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - guardian_management
  - student_management
  - notifications
  - data_privacy
  - audit_logs
dependencies:
  - student_management
  - guardian_management
  - roles_permissions
  - notifications
tags:
  - health
  - medical
  - clinic
  - allergies
  - medication
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama student_health: catatan kesehatan siswa (alergi/kondisi/obat/imunisasi/restriksi) dan kunjungan UKS dengan status open/treated/referred/closed, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-299 sampai AKSAR-302. Consent, obat terjadwal, darurat, dan laporan ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Student Health Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `student_health_notes` dan `student_health_visits` di modul `wellbeing`.
2. Catatan kesehatan per siswa dengan kategori, deskripsi, tanggal, pencatat.
3. Kunjungan UKS dengan keluhan, tindakan, petugas, status, dan penyelesaian.
4. API tambah/daftar catatan, catat/daftar kunjungan, selesaikan kunjungan.
5. Permission `wellbeing.health.view`/`manage` + policy.
6. Test validasi, isolasi, kunjungan, penyelesaian, dan policy.

Fase ini sengaja **tidak** membangun:

- Profil kesehatan lengkap, golongan darah, kondisi kronis terstruktur, disabilitas.
- Alergi/restriksi makanan terstruktur dan instruksi darurat.
- Obat, jadwal, log pemberian, consent, inventory, disposal.
- Imunisasi, pemeriksaan fisik, visi/pendengaran/gigi, skrining.
- Emergency contacts, dokter/rumah sakit, asuransi.
- Consent medis, sharing ke guru, akses orang tua/siswa.
- Referral eksternal, follow-up, incident escalation, safeguarding.
- Laporan, alert, notifikasi.
- Koreksi, verifikasi, audit, retensi, legal hold, export, deletion.
- Field-level permission dan enkripsi khusus.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/student_health/v1.md` | Scope data, restriksi, emergency, medikasi, consent/privacy, UKS, imunisasi, lifecycle, alerts |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/guardian_management/implementation-v1.md` | Wali |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-299 | Spesifikasi ini | Dikerjakan |
| AKSAR-300 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-299 |
| AKSAR-301 | Test matrix validasi/isolasi/kunjungan, check proyek | Menunggu AKSAR-300 |
| AKSAR-302 | Review kesiapan, risiko, readback | Menunggu AKSAR-301 |
| Lanjutan | Profil lengkap, obat, consent, darurat, imunisasi, UKS penuh, alert, audit, retensi, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Catatan kesehatan | `student_health_notes` | `wellbeing` |
| F2 | Kunjungan UKS | `student_health_visits` | `wellbeing` |
| F3 | Tambah/daftar catatan | `AddHealthNote`, `HealthNotes` | `wellbeing` |
| F4 | Catat/daftar kunjungan | `RecordHealthVisit`, `HealthVisits` | `wellbeing` |
| F5 | Selesaikan kunjungan | `ResolveHealthVisit` | `wellbeing` |
| F6 | Permission + policy | `ViewStudentHealth`/`ManageStudentHealth` | `wellbeing` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Perawat/nurse | Mencatat kesehatan bila role memiliki permission. |
| `school_admin` | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Hanya info darurat tertentu `Belum ditetapkan`. |
| Siswa/orang tua | Akses `Belum ditetapkan`. |
| Principal | Konfidensial `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Data medis sangat sensitif; akses hanya melalui permission khusus.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `student_health_notes`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `category` | varchar(30) | CHECK (`allergy`, `condition`, `medication`, `immunization`, `restriction`, `other`) |
| `description` | text | NOT NULL |
| `recorded_on` | date | NOT NULL |
| `recorded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, student_id`.

### 6.2 `student_health_visits`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK cascade |
| `visited_at` | timestamp UTC | NOT NULL |
| `complaint` | text | NOT NULL |
| `action` | text | NULLABLE |
| `attended_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `status` | varchar(20) | CHECK (`open`, `treated`, `referred`, `closed`), DEFAULT `open` |
| `resolved_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, student_id`, `status`.

### 6.3 Model

- `wellbeing/models.HealthNote` dengan enum `HealthNoteCategory`.
- `wellbeing/models.HealthVisit` dengan enum `HealthVisitStatus`, relasi `Student`, `Attendant`.

## 7. API

File: `modules/wellbeing/health.go`.

```go
type HealthNoteInput struct {
	StudentID   int64
	Category    models.HealthNoteCategory
	Description string
	RecordedOn  date.Date
	RecordedBy  *int64
}

type HealthVisitInput struct {
	StudentID  int64
	VisitedAt  time.Time
	Complaint  string
	AttendedBy *int64
}

func AddHealthNote(ctx context.Context, in HealthNoteInput) (*models.HealthNote, error)
func HealthNotes(ctx context.Context, studentID int64) ([]models.HealthNote, error)
func RecordHealthVisit(ctx context.Context, in HealthVisitInput) (*models.HealthVisit, error)
func ResolveHealthVisit(ctx context.Context, id int64, status models.HealthVisitStatus, action string) (*models.HealthVisit, error)
func HealthVisits(ctx context.Context, studentID int64) ([]models.HealthVisit, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Siswa harus sekolah context → `404`.
3. Kategori default **DEFAULT TEKNIS** `other`; harus valid.
4. Deskripsi/keluhan wajib 1–5000 (catatan) / 1–2000 (keluhan).
5. `recorded_on`/`visited_at` tidak boleh masa depan → `422`; kosong → sekarang/hari ini.
6. Kunjungan baru status `open`.
7. `ResolveHealthVisit`: school-scoped → `404`; hanya `open`; status tujuan harus `treated`/`referred`/`closed` → `422` bila `open`/invalid; tindakan maks 2000; mengisi `resolved_at`; kedua `422`.
8. Daftar catatan/kunjungan per siswa urut terbaru.

## 8. Policy

File: `policies/school.go`.

```go
func ViewStudentHealth(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageStudentHealth(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `wellbeing.health.view`; manage wajib `wellbeing.health.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Catatan dan kunjungan selalu sekolah context.
- Siswa lintas sekolah ditolak.
- Data medis tidak dibagikan otomatis ke guru/orang tua.
- Consent, emergency sharing, field-level permission `Belum ditetapkan`.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran data medis | Context + FK + test |
| Data medis bocor ke guru | Pelanggaran privasi | Permission khusus; sharing ditunda |
| Tanggal masa depan | Data salah | Validasi |
| Kunjungan ditutup ganda | Status tidak konsisten | Status check + test |
| Tanpa consent | Pelanggaran | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-300

- [ ] Migration dua tabel berjalan.
- [ ] Catatan dibuat dengan kategori valid dan tanggal tidak masa depan.
- [ ] Kunjungan dibuat dengan status open.
- [ ] Kunjungan diselesaikan dengan status/tindakan/metadata; kedua `422`.
- [ ] Siswa sekolah lain `404`.
- [ ] Daftar per siswa ter-scope dan urut.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `wellbeing`

File: `modules/wellbeing/health_test.go`, package `wellbeing_test`.

| Test | Isi |
| --- | --- |
| `TestAddHealthNote` | Tersimpan + daftar |
| `TestHealthNoteValidates` | Kategori/deskripsi/tanggal |
| `TestHealthNoteIsSchoolScoped` | `404` |
| `TestRecordHealthVisit` | Tersimpan + open |
| `TestHealthVisitValidates` | Keluhan/waktu |
| `TestResolveHealthVisit` | Metadata; kedua `422`; status open invalid |
| `TestHealthVisitsFilterStudent` | Isolasi |
| `TestHealthVisitIsSchoolScoped` | `404` |
| `TestViewHealthPolicy` | Allow/deny |
| `TestManageHealthPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Profil lengkap, obat, consent, sharing, emergency, imunisasi, pemeriksaan, referral, follow-up, safeguard, alert, notifikasi, laporan, koreksi, audit, retensi, akses orang tua/siswa, UI.

## 13. Rencana implementasi file

- `modules/wellbeing/database/migrations/2026_12_14_005000_wellbeing_create_student_health_notes_table.go`
- `modules/wellbeing/database/migrations/2026_12_14_005010_wellbeing_create_student_health_visits_table.go`
- `modules/wellbeing/database/migrations/migrations.go`
- `modules/wellbeing/models/health_note.go`
- `modules/wellbeing/models/health_visit.go`
- `modules/wellbeing/health.go`
- `modules/wellbeing/health_test.go`
- `modules/wellbeing/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Field kesehatan final dan klasifikasi | **`Belum ditetapkan`** | `student_health` v2 |
| Restriksi makanan/obat/lingkungan | **`Belum ditetapkan`** | `student_health` v2 |
| Instruksi darurat dan rescue medication | **`Belum ditetapkan`** | `student_health` v2 |
| Kontak darurat, dokter, rumah sakit, asuransi | **`Belum ditetapkan`** | `guardian_management` + `student_health` v2 |
| Medikasi, jadwal, log, inventory | **`Belum ditetapkan`** | `student_health` v2 |
| Consent medis dan sharing | **`Belum ditetapkan`** | `data_privacy` |
| Imunisasi dan pemeriksaan | **`Belum ditetapkan`** | `student_health` v2 |
| Referral dan follow-up UKS | **`Belum ditetapkan`** | `student_health` v2 |
| Alert dan notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Field-level permission dan enkripsi | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Koreksi, audit, retensi, legal hold | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| Akses orang tua/siswa | **`Belum ditetapkan`** | `parent_portal` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
