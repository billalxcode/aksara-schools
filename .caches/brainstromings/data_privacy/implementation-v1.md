---
title: "Data Privacy Implementation"
feature: "data_privacy"
slug: "data_privacy"
version: "v1"
status: "draft"
created_at: "2026-12-13T02:30:00Z"
updated_at: "2026-12-13T02:30:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - compliance
  - legal
  - school_admin
  - platform_admin
  - student
  - parent
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - security_compliance
  - audit_logs
  - backup_restore
  - data_import_export
  - student_management
  - guardian_management
dependencies:
  - multi_tenancy
  - audit_logs
tags:
  - privacy
  - gdpr
  - retention
  - consent
  - data-subject-rights
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama data_privacy: tabel consent per sekolah, grant/revoke/check/list, partial unique untuk consent aktif, permission + policy, kriteria, dan rencana test backend untuk AKSAR-84 sampai AKSAR-87."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Data Privacy — Implementation Specification v1

`.caches/brainstromings/data_privacy/v1.md` belum mencatat keputusan final. Spesifikasi ini membangun mekanik consent yang tercantum di `database_schema` dan dibutuhkan semua modul, dengan **DEFAULT TEKNIS** berlabel. Regulasi, retensi, data subject rights penuh, dan deletion propagation tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `consents` per sekolah dengan riwayat grant/revoke.
2. API `GrantConsent`, `RevokeConsent`, `HasConsent`, `ConsentsOf`.
3. Partial unique index agar hanya satu consent aktif per subject + purpose.
4. Permission `identity.consents.manage` + policy.
5. Test lifecycle, idempotensi, isolasi sekolah, validasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Regulasi dan legal basis, data inventory, klasifikasi PII, data controller/processor.
- Data subject request intake/verification/tracking, export, correction, deletion, restriction, objection.
- Retention, archive, legal hold, backup retention, deletion propagation.
- Parent/guardian verification untuk minor.
- Consent per photo publication, medical, marketing, atau data sharing di luar mekanik umum.
- Privacy policy, DPA, cookie/analytics consent, incident/breach.
- Anonymization/pseudonymization.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/data_privacy/v1.md` | Daftar pertanyaan dan risiko; belum ada keputusan final |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `consents` |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Permission, policy, tenant isolation |
| `.caches/brainstromings/audit_logs/implementation-v1.md` | Audit perubahan consent dapat dicatat dengan `RecordAudit` |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `authorization.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah; belum ada keputusan final yang bisa dilanggar.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-84 | Spesifikasi ini | Dikerjakan |
| AKSAR-85 | Tabel, model, consent API, permission, policy, test dasar | Menunggu AKSAR-84 |
| AKSAR-86 | Test matrix lifecycle, isolasi, validasi, check proyek | Menunggu AKSAR-85 |
| AKSAR-87 | Review kesiapan, risiko, readback | Menunggu AKSAR-86 |
| Fase lanjutan | Legal basis, rights, retensi, deletion, export, incident, DPA, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Penyimpanan consent | `consents` | `identity` |
| F2 | Grant consent | `identity.GrantConsent` | `identity` |
| F3 | Revoke consent | `identity.RevokeConsent` | `identity` |
| F4 | Cek consent aktif | `identity.HasConsent` | `identity` |
| F5 | Daftar consent subject | `identity.ConsentsOf` | `identity` |
| F6 | Satu consent aktif per purpose | Partial unique index | `identity` |
| F7 | Permission + policy | `identity.consents.manage`, `identity/policies.ManageConsents` | `identity` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola consent bila role memiliki `identity.consents.manage`. |
| Parent/guardian | Memberi/mencabut consent `Belum ditetapkan` (verifikasi minor). |
| Student | Hak akses sendiri `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |
| `developer` | Memakai API consent. |
| `compliance` / legal | Menunggu kebijakan retensi dan legal basis. |

- Seeder `identity:permissions` otomatis menyertakan permission baru dari katalog.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `consents`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `user_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `subject_type` | varchar(50) | NOT NULL |
| `subject_id` | varchar(100) | NOT NULL |
| `purpose` | varchar(100) | NOT NULL |
| `granted_at` | timestamp UTC | NOT NULL |
| `revoked_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE (school_id, subject_type, subject_id, purpose) WHERE revoked_at IS NULL` (partial, raw SQL).
- Index `school_id, subject_type, subject_id`.
- Index `purpose`.

**DEFAULT TEKNIS:** `subject_id` varchar agar dapat menunjuk student/user/guardian sebelum tabel orang ada.

### 6.2 Model

`identity/models.Consent` dengan relasi `School` dan `User`.

## 7. API consent

File: `modules/identity/consent.go`.

```go
type ConsentInput struct {
	SubjectType string
	SubjectID   string
	Purpose     string
	UserID      *int64
}

func GrantConsent(ctx context.Context, in ConsentInput) (*models.Consent, error)
func RevokeConsent(ctx context.Context, consentID int64) (*models.Consent, error)
func HasConsent(ctx context.Context, subjectType, subjectID, purpose string) (bool, error)
func ConsentsOf(ctx context.Context, subjectType, subjectID string) ([]models.Consent, error)
```

Aturan:

1. Sekolah selalu dari context (`platform.SchoolID`).
2. `subject_type`, `subject_id`, `purpose` divalidasi pola `^[a-z][a-z0-9_]*$`/key stabil dan panjang maksimum; kosong → `422`.
3. `GrantConsent` idempotent: bila consent aktif untuk subject + purpose sudah ada, kembalikan baris itu tanpa membuat baru.
4. Consent yang sudah revoked boleh dibuat ulang; baris lama tetap sebagai riwayat.
5. `RevokeConsent` school-scoped; `revoked_at = now`; revoke kedua → `422`; consent sekolah lain → `404`.
6. `HasConsent` hanya baris aktif (`revoked_at IS NULL`) sekolah context.
7. `ConsentsOf` school-scoped, urut `id DESC`.
8. Audit grant/revoke dapat dicatat pemanggil via `platform.RecordAudit`; integrasi otomatis **`Belum ditetapkan`**.
9. `user_id` dicatat sebagai actor yang memberi; verifikasi actor terhadap sekolah adalah tanggung jawab pemanggil sampai scope engine ada.

## 8. Policy

File: `modules/identity/policies/consent.go`.

```go
func ManageConsents() auth.Ability[appmodels.User]
```

- Wajib `identity.consents.manage`.
- Scope subject (self/child/class) **`Belum ditetapkan`**; fase ini hanya permission.

## 9. Tenant isolation dan keamanan

- Semua query consent memuat `school_id` context.
- Consent sekolah lain tidak dapat dibaca atau dicabut.
- Partial unique mencegah dua consent aktif.
- Tidak ada PII pada log; detail consent adalah metadata purpose.
- Consent bukan pengganti permission atau legal basis.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Consent ganda aktif | Ambigu | Partial unique + test |
| Cross-school consent | Privasi bocor | Context-scoped + test |
| Consent revoked masih aktif | Pelanggaran | Query `revoked_at IS NULL` + test |
| Actor tidak valid | Jejak salah | Scope engine `Belum ditetapkan` |
| Tanpa legal basis | Compliance | Fase keputusan berikutnya |
| Tanpa deletion propagation | Data tertinggal | Fase data privacy berikutnya |

## 11. Kriteria selesai AKSAR-85

- [ ] Migration `consents` dengan partial unique aktif.
- [ ] Grant menyimpan sekolah context, granted_at, actor.
- [ ] Grant ulang idempotent; grant setelah revoke membuat riwayat baru.
- [ ] Revoke mengisi revoked_at dan `HasConsent` menjadi false.
- [ ] Revoke consent sekolah lain `404`.
- [ ] Validasi input `422`.
- [ ] `ConsentsOf` hanya sekolah context.
- [ ] Policy allow hanya dengan permission.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `identity`

File: `modules/identity/consent_test.go`, package `identity_test`.

| Test | Isi |
| --- | --- |
| `TestGrantConsent` | Tersimpan + granted_at + actor |
| `TestGrantConsentIsIdempotent` | Satu baris aktif |
| `TestGrantAfterRevokeKeepsHistory` | Dua baris, satu aktif |
| `TestRevokeConsent` | revoked_at terisi, `HasConsent` false |
| `TestRevokeConsentTwice` | `422` |
| `TestRevokeConsentIsSchoolScoped` | `404` |
| `TestHasConsentRequiresTenant` | Error tanpa tenant |
| `TestActiveConsentIsUnique` | Unique violation |
| `TestConsentsOfIsSchoolScoped` | A vs B |
| `TestConsentInputValidation` | Subject/purpose invalid |
| `TestManageConsentsPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Legal basis, rights request, export, deletion, retention, backup, minor verification, DPA, incident, UI.

## 13. Rencana implementasi file

- `modules/identity/database/migrations/2026_12_13_001000_identity_create_consents_table.go`
- `modules/identity/database/migrations/migrations.go`
- `modules/identity/models/consent.go`
- `modules/identity/database/factories/consent.go`
- `modules/identity/consent.go`
- `modules/identity/consent_test.go`
- `modules/identity/policies/consent.go`
- `modules/identity/permissions/catalog.go` (permission baru)
- `modules/identity/module.go` (tabel)

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Regulasi dan legal basis | **`Belum ditetapkan`** | `data_privacy` v2 |
| Data inventory dan klasifikasi PII | **`Belum ditetapkan`** | `data_privacy` v2 |
| Controller/processor dan DPA | **`Belum ditetapkan`** | `data_privacy` v2 |
| Consent types dan siapa yang berhak memberi | **`Belum ditetapkan`** | `data_privacy` v2 |
| Verifikasi parent/guardian untuk minor | **`Belum ditetapkan`** | `data_privacy` v2 |
| Data subject rights dan alur request | **`Belum ditetapkan`** | `data_privacy` v2 |
| Retention, archive, legal hold, backup | **`Belum ditetapkan`** | `data_privacy` v2 + `backup_restore` |
| Deletion/anonymization propagation | **`Belum ditetapkan`** | `data_privacy` v2 |
| Redaksi PII di log | **`Belum ditetapkan`** | `security_compliance` |
| Privacy policy, cookie consent, incident | **`Belum ditetapkan`** | `data_privacy` v2 |
| UI/form consent | **`Belum ditetapkan`** | portall terkait |
