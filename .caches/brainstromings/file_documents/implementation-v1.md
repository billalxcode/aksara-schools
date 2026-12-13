---
title: "Files & Documents Implementation"
feature: "file_documents"
slug: "file_documents"
version: "v1"
status: "draft"
created_at: "2026-12-13T05:00:00Z"
updated_at: "2026-12-13T05:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - teacher
  - student
  - parent
  - staff
  - platform_admin
  - security
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - templates_documents
  - data_privacy
  - backup_restore
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - files
  - documents
  - storage
  - sharing
  - versioning
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama file_documents: metadata file per sekolah, penyimpanan pada storage namespace tenant, checksum, validasi, baca/hapus school-scoped, permission + policy, kriteria, dan rencana test backend untuk AKSAR-109 sampai AKSAR-112."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Files & Documents — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/file_documents/v1.md` menjadi rancangan implementasi backend untuk tugas AKSAR-109 sampai AKSAR-112. Slice pertama membatasi ke penyimpanan file inti dengan isolasi tenant; versi, sharing, preview, scanning, dan template bertahap tetap **`Belum ditetapkan`**.

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `files` untuk metadata file per sekolah.
2. Penyimpanan byte pada storage namespace tenant (`schools/{school_id}/files/...`).
3. API `StoreFile`, `File`, `FileContent`, `DeleteFile`.
4. Checksum SHA-256, ukuran, MIME, nama asli, kategori.
5. Permission `documents.files.view`/`documents.files.manage` + policy.
6. Test isolasi sekolah, storage path, validasi, dan compensation saat DB gagal.

Fase ini sengaja **tidak** membangun:

- Folder, tag, versi file, replace/restore, generated documents, template, signature/seal.
- Sharing, public link, external email, per-file permission.
- Preview, thumbnail, OCR, image processing.
- Virus/malware scanning, MIME sniffing, blocked-type policy final.
- Quota, storage limit per plan, retention, soft delete, backup/restore file.
- Download logging, audit, correction, reversal, reprint, reissue, revocation.
- Upload HTTP handler, UI, dan file picker.
- Enkripsi file at-rest di luar enkripsi disk/backup.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/file_documents/v1.md` | Scope, tipe dokumen, organisasi, akses, sharing, preview, scanning, versioning, retensi, audit |
| `.caches/brainstromings/multi_tenancy/implementation-v1.md` | Tenant context dan `StoragePath` |
| `.caches/brainstromings/roles_permissions/implementation-v1.md` | Permission, policy, default deny |
| `.caches/brainstromings/database_schema/v1.md` | `files.path`, binary tidak di DB |
| `go.laravel.com v0.3.0` docs | `filesystem.md`, `models.md`, `schema.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-109 | Spesifikasi ini | Dikerjakan |
| AKSAR-110 | Tabel, model, storage API, permission, policy, test dasar | Menunggu AKSAR-109 |
| AKSAR-111 | Test matrix tenant/storage/validasi, check proyek | Menunggu AKSAR-110 |
| AKSAR-112 | Review kesiapan, risiko, readback | Menunggu AKSAR-111 |
| Fase lanjutan | Versi, sharing, preview, scan, quota, generated document, template, retention, audit, UI | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Metadata file | `files` | `documents` |
| F2 | Simpan file | `documents.StoreFile` | `documents` |
| F3 | Baca metadata | `documents.File` | `documents` |
| F4 | Baca isi | `documents.FileContent` | `documents` |
| F5 | Hapus file | `documents.DeleteFile` | `documents` |
| F6 | Namespace tenant | `platform.StoragePath` | `platform` |
| F7 | Permission + policy | `documents.PermissionFiles*`, `policies.ViewFile`/`ManageFile` | `documents` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| `school_admin` | Mengelola file sekolah bila role memiliki permission. |
| Guru/staff | Melihat/mengunggah sesuai permission; matrix **`Belum ditetapkan`**. |
| Siswa/orang tua | Hanya file yang diizinkan; per-file permission **`Belum ditetapkan`**. |
| Platform admin | Tidak mendapat akses file tenant tanpa membership. |
| `security` | Memeriksa namespace, validasi, dan tidak ada path traversal. |
| `developer` | Memakai API storage. |

- Permission `documents.files.view` dan `documents.files.manage` dideklarasikan modul; seeding **`Belum ditetapkan`**.
- Per-file permission dan share target **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `files`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK `schools(id)` cascade |
| `uploaded_by` | bigint | NULLABLE FK `users(id)` null on delete |
| `disk` | varchar(20) | NOT NULL |
| `path` | varchar(255) | NOT NULL UNIQUE |
| `original_name` | varchar(255) | NOT NULL |
| `mime_type` | varchar(100) | NOT NULL |
| `size_bytes` | bigint | NOT NULL |
| `checksum` | varchar(64) | NOT NULL (SHA-256 hex) |
| `category` | varchar(60) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, id`, `uploaded_by`, `category`.

- Binary tidak disimpan di PostgreSQL; `path` menunjuk storage.

### 6.2 Model

`documents/models.File` dengan relasi `School` dan `Uploader`.

## 7. API file

File: `modules/documents/files.go`.

```go
const MaxFileSize = 10 << 20

type FileInput struct {
	OriginalName string
	MimeType     string
	Category     string
	UploadedBy   *int64
	Content      []byte
}

func StoreFile(ctx context.Context, in FileInput) (*models.File, error)
func File(ctx context.Context, fileID int64) (*models.File, error)
func FileContent(ctx context.Context, fileID int64) ([]byte, error)
func DeleteFile(ctx context.Context, fileID int64) error
```

Aturan:

1. Sekolah selalu dari context.
2. `OriginalName` wajib, trim, maks 255; ekstensi diambil dari nama asli maks 10 karakter.
3. `MimeType` wajib format `type/subtype` lowercase, maks 100.
4. `Category` opsional pola `^[a-z][a-z0-9_]*$`, maks 60.
5. `Content` wajib 1 byte sampai 10 MiB (**DEFAULT TEKNIS**); batas final per plan **`Belum ditetapkan`**.
6. Path = `platform.StoragePath(ctx, "files", <random hex 16><ext>)`; disk = default filesystem.
7. Byte ditulis ke storage sebelum baris dibuat. Bila insert gagal, file storage dihapus (compensation).
8. Checksum = SHA-256 hex dari isi.
9. `File`/`FileContent`/`DeleteFile` memakai query school-scoped; bukan sekolah context → `404`.
10. `FileContent` memakai `GetWithLimit` sesuai batas.
11. `DeleteFile` menghapus storage lalu baris.
12. Path traversal dicegah karena path dibuat server, bukan dari input.
13. Scan malware, validasi MIME nyata, dan blocked extension **`Belum ditetapkan`**.

## 8. Policy

File: `policies/school.go`.

```go
func ViewFile(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageFile(school *platformmodels.School) auth.Ability[appmodels.User]
```

- `ViewFile` wajib `documents.files.view`.
- `ManageFile` wajib `documents.files.manage`.
- Sekolah context harus sama; default deny; tanpa bypass platform admin.

## 9. Tenant isolation dan keamanan

- Path selalu memuat `schools/{school_id}/`.
- Metadata dan isi dibaca dengan `school_id` context.
- Nama file asli tidak dipakai sebagai path.
- MIME dari client belum dipercaya; sniffing/scanning `Belum ditetapkan`.
- Tidak ada public URL pada fase ini.
- File sekolah lain tidak terlihat lewat ID.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Path traversal | Baca/tulis di luar namespace | Path server-generated |
| Cross-tenant file | Kebocoran | school_id context + test |
| Malware | Infeksi | Scanning `Belum ditetapkan`; batasi ukuran |
| MIME palsu | File berbahaya | Sniffing `Belum ditetapkan` |
| Orphan storage | Biaya | Compensation saat insert gagal; cleanup job `Belum ditetapkan` |
| Orphan metadata | File hilang | Delete berurutan + test |
| Quota tak terbatas | Biaya | `Belum ditetapkan` |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-110

- [ ] Migration `files` berjalan.
- [ ] `StoreFile` menulis byte ke `schools/{id}/files/...` dan metadata lengkap.
- [ ] Checksum dan size benar.
- [ ] `FileContent` mengembalikan isi yang sama; sekolah lain `404`.
- [ ] `DeleteFile` menghapus baris dan objek storage.
- [ ] Validasi nama/MIME/kategori/ukuran/kosong `422`.
- [ ] Compensation menghapus storage bila insert gagal.
- [ ] Dua sekolah memakai prefix path berbeda.
- [ ] Policy allow hanya dengan permission dan sekolah sama.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `documents`

File: `modules/documents/files_test.go`, package `documents_test`, memakai `laraveltest.FakeDisk()`.

| Test | Isi |
| --- | --- |
| `TestStoreFile` | Metadata + path prefix + disk + checksum + ukuran |
| `TestFileContent` | Isi sama persis |
| `TestFileIsSchoolScoped` | Sekolah lain `404` |
| `TestDeleteFile` | Baris dan objek hilang |
| `TestStoreFileValidates` | Nama/MIME/kategori/kosong/terlalu besar `422` |
| `TestFilesUseDistinctSchoolNamespaces` | Prefix berbeda |
| `TestViewFilePolicy` | Allow/deny/other school |
| `TestManageFilePolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Versi, sharing, public link, preview, thumbnail, OCR, scan, quota, retention, backup, audit, generated document, template, upload HTTP, UI.

## 13. Rencana implementasi file

- `modules/documents/database/migrations/2026_12_13_001500_documents_create_files_table.go`
- `modules/documents/database/migrations/migrations.go`
- `modules/documents/models/file.go`
- `modules/documents/files.go`
- `modules/documents/files_test.go`
- `modules/documents/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Entitas pemilik attachment dan tipe dokumen final | **`Belum ditetapkan`** | `file_documents` v2 |
| File type allow/block, size per plan, quota | **`Belum ditetapkan`** | `file_documents` v2 + `subscription_billing` |
| Storage backend dan bucket per tenant | **`Belum ditetapkan`** | deployment |
| Folder, tag, kategori final | **`Belum ditetapkan`** | `file_documents` v2 |
| Per-file permission dan share target | **`Belum ditetapkan`** | `file_documents` v2 |
| Public link, expiry, password, revoke | **`Belum ditetapkan`** | `file_documents` v2 |
| Preview, thumbnail, OCR | **`Belum ditetapkan`** | `file_documents` v2 |
| Virus/MIME scanning | **`Belum ditetapkan`** | `security_compliance` |
| Versi, replace, restore | **`Belum ditetapkan`** | `file_documents` v2 |
| Generated document, reprint, reissue, revocation | **`Belum ditetapkan`** | `templates_documents` |
| Retention, soft delete, backup, audit | **`Belum ditetapkan`** | `file_documents` v2 + `backup_restore` + `audit_logs` |
| Upload handler, UI, download endpoint | **`Belum ditetapkan`** | portal terkait |
