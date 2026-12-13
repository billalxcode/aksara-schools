---
title: "Guardian & Parent Management Implementation"
feature: "guardian_management"
slug: "guardian_management"
version: "v1"
status: "draft"
created_at: "2026-12-13T19:00:00Z"
updated_at: "2026-12-13T19:00:00Z"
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
  - staff
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - student_management
  - parent_portal
  - messaging
  - notifications
  - student_discipline
  - data_privacy
dependencies:
  - student_management
  - user_accounts_authentication
  - roles_permissions
tags:
  - parents
  - guardians
  - family
  - contacts
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama guardian_management: profil wali per sekolah, relasi siswa-wali dengan flag primary/emergency/billing/pickup, link/unlink, partial unique primary, permission + policy, kriteria, dan rencana test backend untuk AKSAR-209 sampai AKSAR-212. Consent, custody, portal, dan verifikasi ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Guardian & Parent Management Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `guardians` per sekolah.
2. Tabel relasi `student_guardians` dengan flag primary, emergency, billing, pickup.
3. API `CreateGuardian`, `Guardians`, `UpdateGuardian`, `LinkGuardian`, `UnlinkGuardian`, `GuardiansOf`.
4. Satu wali primary per siswa (partial unique).
5. Permission `people.guardians.view`/`manage` + policy.
6. Test validasi, relasi, isolasi, primary, unlink, dan policy.

Fase ini sengaja **tidak** membangun:

- Akun portal wali, invitation, verifikasi email/telepon.
- Consent records, permission per wali per anak, field-level permission.
- Custody/legal restriction, blocked pickup, confidential notes.
- Authorized pickup list dan verifikasi penjemputan.
- Sibling/family grouping dan billing grouping.
- Change request self-service, effective dating, history/audit.
- Archive/remove workflow.
- Komunikasi, notifikasi, atau messaging.
- UI/form.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/guardian_management/v1.md` | Tipe wali, kontak, permission, consent, verifikasi perubahan, custody/restriction, sibling, scope |
| `.caches/brainstromings/student_management/implementation-v1.md` | Siswa |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-209 | Spesifikasi ini | Dikerjakan |
| AKSAR-210 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-209 |
| AKSAR-211 | Test matrix validasi/relasi/isolasi/primary, check proyek | Menunggu AKSAR-210 |
| AKSAR-212 | Review kesiapan, risiko, readback | Menunggu AKSAR-211 |
| Lanjutan | Consent, permission per anak, custody, pickup, portal, verifikasi, history, archive, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Profil wali | `guardians` | `people` |
| F2 | Relasi siswa-wali | `student_guardians` | `people` |
| F3 | Buat/ubah/daftar wali | `CreateGuardian`, `UpdateGuardian`, `Guardians` | `people` |
| F4 | Link/unlink | `LinkGuardian`, `UnlinkGuardian` | `people` |
| F5 | Wali per siswa | `GuardiansOf` | `people` |
| F6 | Permission + policy | `people.guardians.view/manage`, `policies.ViewGuardians`/`ManageGuardians` | `people` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola wali bila role memiliki permission. |
| Registrar | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/staff | Hanya bila diberi permission. |
| Parent/wali | Portal akses **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

- Permission `people.guardians.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**.
- Matrix role **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `guardians`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `user_id` | bigint | NULLABLE FK `users(id)` null on delete |
| `name` | varchar(150) | NOT NULL |
| `relationship` | varchar(20) | CHECK (`father`, `mother`, `guardian`, `grandparent`, `sibling`, `relative`, `foster`, `other`) |
| `email` | varchar(150) | NULLABLE |
| `phone` | varchar(30) | NULLABLE |
| `verified_at` | timestamp UTC | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id`, `user_id`.

### 6.2 `student_guardians`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `student_id` | bigint | FK `students(id)` cascade |
| `guardian_id` | bigint | FK `guardians(id)` cascade |
| `is_primary` | boolean | NOT NULL DEFAULT false |
| `is_emergency` | boolean | NOT NULL DEFAULT false |
| `receives_billing` | boolean | NOT NULL DEFAULT false |
| `can_pickup` | boolean | NOT NULL DEFAULT false |
| `created_at`, `updated_at` | timestamp UTC | |

Index:

- `UNIQUE(student_id, guardian_id)`.
- `UNIQUE (student_id) WHERE is_primary` (partial, raw SQL).
- `guardian_id`.

### 6.3 Model

- `people/models.Guardian` dengan enum `GuardianRelationship`.
- `people/models.StudentGuardian` dengan relasi `Student` dan `Guardian`.

## 7. API

File: `modules/people/guardians.go`.

```go
type GuardianInput struct {
	Name         string
	Relationship models.GuardianRelationship
	Email        string
	Phone        string
	UserID       *int64
}

type GuardianLinkInput struct {
	IsPrimary      bool
	IsEmergency    bool
	ReceivesBilling bool
	CanPickup      bool
}

func CreateGuardian(ctx context.Context, in GuardianInput) (*models.Guardian, error)
func UpdateGuardian(ctx context.Context, id int64, in GuardianInput) (*models.Guardian, error)
func Guardians(ctx context.Context) ([]models.Guardian, error)
func LinkGuardian(ctx context.Context, studentID, guardianID int64, in GuardianLinkInput) (*models.StudentGuardian, error)
func UnlinkGuardian(ctx context.Context, studentID, guardianID int64) error
func GuardiansOf(ctx context.Context, studentID int64) ([]models.StudentGuardian, error)
```

Aturan:

1. Sekolah dari context.
2. `name` wajib 1–150; relationship harus valid (default **DEFAULT TEKNIS** `guardian`).
3. `email` opsional divalidasi `net/mail`, lowercase, maks 150; `phone` opsional pola `^[0-9 +()-]+$`, maks 30.
4. `user_id` bila ada harus user dengan membership aktif sekolah → `404`.
5. Update school-scoped → `404`.
6. Link: siswa dan wali harus sekolah context → `404`; pasangan unik → `422`; primary kedua → `422`.
7. Unlink: baris harus ada → `404`; hard delete.
8. `GuardiansOf`: siswa school-scoped → `404`; eager-load wali; urut primary lalu id.
9. Daftar wali urut nama, school-scoped.

## 8. Policy

File: `policies/school.go`.

```go
func ViewGuardians(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageGuardians(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `people.guardians.view`; manage wajib `people.guardians.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Wali dan relasi selalu sekolah context.
- Siswa/wali lintas sekolah ditolak.
- Data kontak adalah PII; akses school-scoped dan permission.
- Consent/custody restriction belum ada → tidak boleh dipakai untuk pickup final.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran PII | Context + FK + test |
| Wali ganda | Data ganda | Unique pair |
| Dua primary | Ambiguitas kontak | Partial unique + test |
| Custody belum ada | Anak diambil orang tidak berhak | `Belum ditetapkan`; jangan pakai pickup |
| PII berlebih | Privasi | Field minimal + permission |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-210

- [ ] Migration dua tabel berjalan.
- [ ] Wali dibuat dengan validasi dan email lowercase.
- [ ] User wali tanpa membership `404`; dengan membership OK.
- [ ] Link menyimpan flag; primary kedua `422`; pasangan duplikat `422`.
- [ ] Siswa/wali sekolah lain `404`.
- [ ] Unlink menghapus; kedua `404`.
- [ ] `GuardiansOf` memuat wali dan hanya sekolah context.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `people`

File: `modules/people/guardians_test.go`, package `people_test`.

| Test | Isi |
| --- | --- |
| `TestCreateGuardian` | Field + email lowercase + daftar |
| `TestCreateGuardianValidates` | Nama/relationship/email/phone |
| `TestGuardianUserIsSchoolScoped` | `404` vs membership |
| `TestGuardiansAreSchoolScoped` | A vs B |
| `TestUpdateGuardian` | Field berubah |
| `TestLinkGuardian` | Flag + `GuardiansOf` memuat wali |
| `TestLinkRejectsOtherSchoolRelations` | `404` siswa/wali |
| `TestLinkDuplicate` | `422` |
| `TestPrimaryGuardianIsUnique` | `422` |
| `TestUnlinkGuardian` | Hilang; kedua `404` |
| `TestGuardiansOfIsSchoolScoped` | `404` |
| `TestViewGuardiansPolicy` | Allow/deny |
| `TestManageGuardiansPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Consent, permission per anak, custody, pickup, portal, verifikasi, sibling/family grouping, change request, history, archive, komunikasi, UI.

## 13. Rencana implementasi file

- `modules/people/database/migrations/2026_12_13_003200_people_create_guardians_table.go`
- `modules/people/database/migrations/2026_12_13_003210_people_create_student_guardians_table.go`
- `modules/people/database/migrations/migrations.go`
- `modules/people/models/guardian.go`
- `modules/people/models/student_guardian.go`
- `modules/people/guardians.go`
- `modules/people/guardians_test.go`
- `modules/people/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Field wajib per tipe wali | **`Belum ditetapkan`** | `guardian_management` v2 |
| Verifikasi email/telepon dan portal | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Permission per wali per anak + field-level | **`Belum ditetapkan`** | `roles_permissions` v2 |
| Consent record | **`Belum ditetapkan`** | `data_privacy` |
| Custody/legal restriction, blocked pickup | **`Belum ditetapkan`** | `guardian_management` v2 |
| Authorized pickup + verifikasi | **`Belum ditetapkan`** | `guardian_management` v2 |
| Sibling/family/billing grouping | **`Belum ditetapkan`** | `guardian_management` v2 |
| Change request, effective dating, history | **`Belum ditetapkan`** | `guardian_management` v2 |
| Archive/remove | **`Belum ditetapkan`** | `guardian_management` v2 |
| Audit | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
