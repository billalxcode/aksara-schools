---
title: "Certificates & Awards Implementation"
feature: "certificates_awards"
slug: "certificates_awards"
version: "v1"
status: "draft"
created_at: "2026-12-14T18:00:00Z"
updated_at: "2026-12-14T18:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [school_admin, registrar, teacher, staff, student, parent, principal, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [promotions_graduation, templates_documents, file_documents, events, reporting_analytics]
dependencies: [templates_documents, branding_theming, roles_permissions]
tags: [certificates, awards, diplomas, verification]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama certificates_awards: tipe sertifikat per sekolah, penerbitan sertifikat siswa dengan nomor dan kode verifikasi, pencabutan, verifikasi publik terbatas, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-324 sampai AKSAR-327. Template, PDF, QR, eligibility, dan bulk ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Certificates & Awards Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `certificate_types` dan `certificates` di modul `learning`.
2. Tipe sertifikat per sekolah dengan kode unik.
3. Penerbitan sertifikat untuk siswa dengan nomor dokumen dan kode verifikasi acak.
4. Pencabutan sertifikat dengan alasan.
5. Verifikasi publik terbatas berdasarkan kode verifikasi.
6. Permission `learning.certificates.view`/`manage` + policy.
7. Test validasi, penerbitan, isolasi, pencabutan, verifikasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Eligibility otomatis, rekomendasi, approval multi-step.
- Template, branding, letterhead, logo, seal, signature, stamp, QR image, PDF, print.
- Penghargaan non-sertifikat, bulk issue, delivery, ceremony.
- Koreksi, reprint, reissue, versi/supersedes.
- Notifikasi.
- Laporan.
- Audit dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/certificates_awards/v1.md` | Tipe, eligibility/approval, template/branding/proof, issuance/numbering/delivery, koreksi/reissue/revocation, ceremony/reports/permission |
| `.caches/brainstromings/promotions_graduation/implementation-v1.md` | Kelulusan |
| `.caches/brainstromings/templates_documents/implementation-v1.md` | Template dokumen |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-324 | Spesifikasi ini | Dikerjakan |
| AKSAR-325 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-324 |
| AKSAR-326 | Test matrix validasi/isolasi/revoke/verifikasi, check proyek | Menunggu AKSAR-325 |
| AKSAR-327 | Review kesiapan, risiko, readback | Menunggu AKSAR-326 |
| Lanjutan | Eligibility, approval, template/PDF/QR, bulk, delivery, ceremony, koreksi/reissue, notifikasi, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Tipe sertifikat | `certificate_types` | `learning` |
| F2 | Sertifikat | `certificates` | `learning` |
| F3 | Buat/daftar tipe | `CreateCertificateType`, `CertificateTypes` | `learning` |
| F4 | Terbitkan | `IssueCertificate` | `learning` |
| F5 | Daftar/detail | `Certificates`, `Certificate` | `learning` |
| F6 | Cabut | `RevokeCertificate` | `learning` |
| F7 | Verifikasi | `VerifyCertificate` | `learning` |
| F8 | Permission + policy | `ViewCertificates`/`ManageCertificates` | `learning` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Menerbitkan/mencabut bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru | Memberi penghargaan `Belum ditetapkan`. |
| Siswa/orang tua | Melihat sertifikat sendiri `Belum ditetapkan`. |
| Verifikator eksternal | Hanya halaman verifikasi kode terbatas. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `learning.certificates.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `certificate_types`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `code` | varchar(30) | NOT NULL |
| `name` | varchar(100) | NOT NULL |
| `description` | text | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, code)`.

### 6.2 `certificates`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `certificate_type_id` | bigint | FK `certificate_types(id)` restrict |
| `student_id` | bigint | NULLABLE FK `students(id)` null on delete |
| `number` | varchar(50) | NULLABLE |
| `title` | varchar(150) | NOT NULL |
| `description` | text | NULLABLE |
| `issued_on` | date | NOT NULL |
| `verification_code` | varchar(40) | NULLABLE |
| `status` | varchar(20) | CHECK (`issued`, `revoked`), DEFAULT `issued` |
| `revoked_at` | timestamp UTC | NULLABLE |
| `revoke_reason` | varchar(255) | NULLABLE |
| `issued_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (school_id, number) WHERE number IS NOT NULL`, `UNIQUE (verification_code) WHERE verification_code IS NOT NULL`, `school_id, student_id`.

**DEFAULT TEKNIS:** nomor `CERT-<tahun>-<id 6 digit>`; kode verifikasi 20 byte acak hex (40 karakter).

### 6.3 Model

`learning/models.CertificateType`, `learning/models.Certificate` dengan enum `CertificateStatus`, relasi `Type`, `Student`, `Issuer`.

## 7. API

File: `modules/learning/certificates.go`.

```go
type CertificateTypeInput struct {
	Code        string
	Name        string
	Description string
}

type CertificateInput struct {
	CertificateTypeID int64
	StudentID         *int64
	Title             string
	Description       string
	IssuedOn          date.Date
	IssuedBy          *int64
}

type CertificateVerification struct {
	Number        string
	Title         string
	SchoolName    string
	RecipientName string
	IssuedOn      date.Date
	Status        models.CertificateStatus
}

func CreateCertificateType(ctx context.Context, in CertificateTypeInput) (*models.CertificateType, error)
func CertificateTypes(ctx context.Context) ([]models.CertificateType, error)
func IssueCertificate(ctx context.Context, in CertificateInput) (*models.Certificate, error)
func Certificates(ctx context.Context, studentID int64) ([]models.Certificate, error)
func Certificate(ctx context.Context, id int64) (*models.Certificate, error)
func RevokeCertificate(ctx context.Context, id int64, reason string) (*models.Certificate, error)
func VerifyCertificate(ctx context.Context, code string) (*CertificateVerification, error)
```

Aturan:

1. Tipe: kode pola `^[a-z][a-z0-9_]*$` maks 30 unik per sekolah; nama 1–100; deskripsi maks 500.
2. Terbitkan: tipe school-scoped → `404`; siswa bila ada school-scoped → `404`; judul 1–150; deskripsi maks 5000; `issued_on` default hari ini dan tidak masa depan → `422`; status `issued`; nomor dan kode dibuat dalam transaksi setelah insert.
3. `Certificates(studentID)`: `0` = semua; siswa bila ada school-scoped; urut terbaru.
4. `Certificate(id)` school-scoped → `404`.
5. Cabut: hanya `issued`; alasan 1–255; status `revoked`, waktu dan alasan; kedua `422`.
6. Verifikasi: **tanpa tenant context**; kode lookup unik; tidak dikenal → `404`; mengembalikan hanya nomor, judul, nama sekolah, nama penerima, tanggal, status. Tidak mengembalikan NIS, kontak, atau data lain.
7. Kode verifikasi dianggap kapabilitas publik; tidak boleh dipakai untuk mengakses data lain.

## 8. Policy

File: `policies/school.go`.

```go
func ViewCertificates(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageCertificates(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `learning.certificates.view`; manage wajib `learning.certificates.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Tipe dan sertifikat selalu sekolah context untuk operasi internal.
- Verifikasi publik sengaja lintas tenant tetapi hanya field terbatas dari satu sertifikat.
- Kode verifikasi acak panjang dan unik.
- Pencabutan tidak menghapus baris.
- PDF/QR/image belum ada.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran sertifikat | Context + FK + test |
| Kode bocor | Verifikasi orang lain | Field terbatas + kode acak |
| Nomor duplikat | Ambiguitas | Partial unique + test |
| Sertifikat dicabut tetap valid | Salah informasi | Verifikasi membaca status |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |
| Template dipalsukan | Pemalsuan dokumen | `Belum ditetapkan` (QR/PDF) |

## 11. Kriteria selesai AKSAR-325

- [ ] Migration dua tabel berjalan.
- [ ] Tipe dibuat; duplikat `422`.
- [ ] Sertifikat diterbitkan dengan nomor + kode.
- [ ] Tipe/siswa sekolah lain `404`.
- [ ] Judul/tanggal divalidasi.
- [ ] Pencabutan mengisi status/waktu/alasan; kedua `422`.
- [ ] Verifikasi kode valid mengembalikan field terbatas; dicabut menunjukkan status; kode asing `404`.
- [ ] Daftar per siswa ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `learning`

File: `modules/learning/certificates_test.go`, package `learning_test`.

| Test | Isi |
| --- | --- |
| `TestCreateCertificateType` | Tersimpan + daftar |
| `TestCertificateTypeValidates` | Kode/nama |
| `TestCertificateTypeDuplicate` | `422` |
| `TestIssueCertificate` | Nomor + kode + status |
| `TestIssueValidates` | Judul/tanggal |
| `TestIssueTypeIsSchoolScoped` | `404` |
| `TestIssueStudentIsSchoolScoped` | `404` |
| `TestCertificatesFilterStudent` | Isolasi |
| `TestCertificateIsSchoolScoped` | `404` |
| `TestRevokeCertificate` | Revoked + alasan; kedua `422` |
| `TestRevokeValidatesReason` | `422` |
| `TestVerifyCertificate` | Field terbatas |
| `TestVerifyRevokedCertificate` | Status revoked |
| `TestVerifyUnknownCode` | `404` |
| `TestViewCertificatesPolicy` | Allow/deny |
| `TestManageCertificatesPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Eligibility, approval, template/PDF/QR, bulk, delivery, ceremony, koreksi/reissue, notifikasi, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/learning/database/migrations/2026_12_14_005500_learning_create_certificate_types_table.go`
- `modules/learning/database/migrations/2026_12_14_005510_learning_create_certificates_table.go`
- `modules/learning/database/migrations/migrations.go`
- `modules/learning/models/certificate_type.go`
- `modules/learning/models/certificate.go`
- `modules/learning/certificates.go`
- `modules/learning/certificates_test.go`
- `modules/learning/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Tipe sertifikat/penghargaan final | **`Belum ditetapkan`** | `certificates_awards` v2 |
| Eligibility dan approval | **`Belum ditetapkan`** | `certificates_awards` v2 |
| Template, branding, signature, stamp, seal | **`Belum ditetapkan`** | `templates_documents` + `branding_theming` |
| QR image, PDF, print | **`Belum ditetapkan`** | `templates_documents` |
| Numbering final | **`Belum ditetapkan`** | `certificates_awards` v2 |
| Delivery dan ceremony | **`Belum ditetapkan`** | `certificates_awards` v2 |
| Koreksi, reprint, reissue, supersede | **`Belum ditetapkan`** | `certificates_awards` v2 |
| Notifikasi | **`Belum ditetapkan`** | `notifications` v2 |
| Laporan | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` + `data_privacy` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
