---
title: "Library Implementation"
feature: "library"
slug: "library"
version: "v1"
status: "draft"
created_at: "2026-12-14T14:00:00Z"
updated_at: "2026-12-14T14:00:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience: [librarian, school_admin, teacher, student, parent, staff, developer]
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features: [inventory_assets, student_management, teacher_management, notifications, reporting_analytics, file_documents]
dependencies: [multi_tenancy, roles_permissions, notifications, file_documents]
tags: [library, books, circulation, inventory]
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama library: katalog buku, kopi, peminjaman/pengembalian dengan borrower tunggal, status kopi, partial unique pinjaman aktif, permission view/manage, kriteria, dan rencana test backend untuk AKSAR-304 sampai AKSAR-307. Reservasi, denda, digital, dan laporan ditunda."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# Library Implementation Specification v1

## 1. Ringkasan

Tujuan fase ini (backend saja, tanpa halaman baru):

1. Tabel `library_books`, `library_copies`, `library_loans` di modul `operations`.
2. Katalog buku dan kopi dengan kode unik per sekolah.
3. Peminjaman ke tepat satu siswa/guru/staff dan pengembalian.
4. Status kopi `available`/`borrowed` dikelola transaksional.
5. API katalog, kopi, pinjam, kembali, daftar pinjaman.
6. Permission `operations.library.view`/`manage` + policy.
7. Test validasi, isolasi, pinjam/kembali, duplikasi, dan policy.

Fase ini sengaja **tidak** membangun:

- Reservasi/antrian/hold/pickup.
- Perpanjangan, batas pinjaman, keterlambatan otomatis, reminder.
- Denda, pembayaran, waiver, lost/damaged replacement.
- Buku digital, lisensi, riwayat baca, anotasi.
- Stocktaking, weeding, barcode/QR/RFID print.
- Laporan dan ekspor.
- Borrower parent/public/class.
- Audit dan UI.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/library/v1.md` | Scope, katalog/kopi, sirkulasi, borrower, reservasi, denda, digital, laporan |
| `.caches/brainstromings/student_management/implementation-v1.md` | Peminjam siswa |
| `.caches/brainstromings/teacher_management/implementation-v1.md` | Peminjam guru |
| `.caches/brainstromings/staff_management/implementation-v1.md` | Peminjam staff |
| `go.laravel.com v0.3.0` docs | `models.md`, `schema.md`, `testing.md` |

Keputusan user tidak diubah; default teknis diberi label **DEFAULT TEKNIS**; yang belum diputuskan **`Belum ditetapkan`**.

## 3. Fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-304 | Spesifikasi ini | Dikerjakan |
| AKSAR-305 | Tabel, model, API, permission, policy, test dasar | Menunggu AKSAR-304 |
| AKSAR-306 | Test matrix validasi/isolasi/pinjam/kembali, check proyek | Menunggu AKSAR-305 |
| AKSAR-307 | Review kesiapan, risiko, readback | Menunggu AKSAR-306 |
| Lanjutan | Reservasi, denda, renewal, lost/damaged, digital, inventory, laporan, audit, UI | `Belum ditetapkan` |

## 4. Fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Katalog | `library_books` | `operations` |
| F2 | Kopi | `library_copies` | `operations` |
| F3 | Peminjaman | `library_loans` | `operations` |
| F4 | Pinjam/kembali | `BorrowBook`, `ReturnBook` | `operations` |
| F5 | Daftar | `Books`, `Copies`, `Loans` | `operations` |
| F6 | Permission + policy | `ViewLibrary`/`ManageLibrary` | `operations` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Pustakawan | Mengelola katalog, kopi, pinjaman bila role memiliki permission. |
| `school_admin` | Sesuai permission; matrix **`Belum ditetapkan`**. |
| Guru/staff/siswa | Meminjam `Belum ditetapkan`; data peminjam ter-scope. |
| Orang tua/publik | `Belum ditetapkan`. |
| Platform admin | Tidak mendapat akses tenant tanpa membership. |

Permission `operations.library.view`/`manage` dideklarasikan; seeding **`Belum ditetapkan`**; matrix **`Belum ditetapkan`**.

## 6. Data dan model

### 6.1 `library_books`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `title` | varchar(200) | NOT NULL |
| `author` | varchar(150) | NULLABLE |
| `isbn` | varchar(20) | NULLABLE |
| `category` | varchar(60) | NULLABLE |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `school_id, title`, `UNIQUE (school_id, isbn) WHERE isbn IS NOT NULL`.

### 6.2 `library_copies`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `book_id` | bigint | FK `library_books(id)` cascade |
| `copy_code` | varchar(40) | NOT NULL |
| `status` | varchar(20) | CHECK (`available`, `borrowed`, `reserved`, `lost`, `damaged`, `retired`), DEFAULT `available` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE(school_id, copy_code)`, `book_id`.

### 6.3 `library_loans`

| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | bigint identity | PK |
| `school_id` | bigint | FK cascade |
| `copy_id` | bigint | FK `library_copies(id)` cascade |
| `student_id` | bigint | NULLABLE FK `students(id)` cascade |
| `teacher_id` | bigint | NULLABLE FK `teachers(id)` cascade |
| `staff_id` | bigint | NULLABLE FK `staff(id)` cascade |
| `borrowed_on` | date | NOT NULL |
| `due_on` | date | NOT NULL |
| `returned_on` | date | NULLABLE |
| `status` | varchar(20) | CHECK (`active`, `returned`, `overdue`, `lost`), DEFAULT `active` |
| `created_at`, `updated_at` | timestamp UTC | |

Index: `UNIQUE (copy_id) WHERE returned_on IS NULL`, `school_id, student_id`, `school_id, teacher_id`, `school_id, staff_id`. CHECK tepat satu peminjam.

### 6.4 Model

`operations/models.LibraryBook`, `LibraryCopy` dengan enum `CopyStatus`, `LibraryLoan` dengan enum `LoanStatus`.

## 7. API

File: `modules/operations/library.go`.

```go
type BookInput struct { Title, Author, ISBN, Category string }
type BorrowerInput struct { StudentID, TeacherID, StaffID *int64 }

func CreateBook(ctx context.Context, in BookInput) (*models.LibraryBook, error)
func Books(ctx context.Context) ([]models.LibraryBook, error)
func AddCopy(ctx context.Context, bookID int64, copyCode string) (*models.LibraryCopy, error)
func Copies(ctx context.Context, bookID int64) ([]models.LibraryCopy, error)
func BorrowBook(ctx context.Context, copyID int64, borrower BorrowerInput, dueOn date.Date) (*models.LibraryLoan, error)
func ReturnBook(ctx context.Context, loanID int64, returnedOn date.Date) (*models.LibraryLoan, error)
func Loans(ctx context.Context, status models.LoanStatus) ([]models.LibraryLoan, error)
```

Aturan:

1. Sekolah dari context; semua baris school-scoped.
2. Buku: judul 1–200; author maks 150; ISBN maks 20 (unik saat terisi); kategori maks 60.
3. Kopi: buku school-scoped → `404`; kode `^[A-Za-z0-9_-]+$` maks 40 unik per sekolah → `422`.
4. Pinjam: kopi school-scoped → `404`; status harus `available` → `422`; tidak ada pinjaman aktif → `422`; tepat satu peminjam dan peminjam school-scoped → `404`/`422`; `due_on` wajib dan setelah hari ini → `422`.
5. Pinjam dalam transaksi: buat baris aktif + kopi `borrowed`.
6. Kembali: pinjaman school-scoped → `404`; hanya aktif → `422`; tanggal kembali default hari ini, tidak sebelum tanggal pinjam → `422`; transaksi menutup baris + kopi `available`; kedua `422`.
7. `Loans(status)` filter opsional, school-scoped.

## 8. Policy

File: `policies/school.go`.

```go
func ViewLibrary(school *platformmodels.School) auth.Ability[appmodels.User]
func ManageLibrary(school *platformmodels.School) auth.Ability[appmodels.User]
```

- View wajib `operations.library.view`; manage wajib `operations.library.manage`.
- Sekolah context sama; default deny.

## 9. Tenant isolation dan keamanan

- Katalog, kopi, pinjaman selalu sekolah context.
- Peminjam lintas sekolah ditolak.
- Riwayat baca siswa sensitif; akses school-scoped + permission.
- Tidak ada data denda pada fase ini.

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Lintas sekolah | Kebocoran riwayat | Context + FK + test |
| Kopi dipinjam ganda | Stok salah | Partial unique + status + test |
| Peminjam ganda | Data ambigu | CHECK + validasi |
| Duplikasi kode kopi | Ambiguitas | Unique |
| Tanpa denda | Buku hilang | Fase berikutnya |
| Tanpa audit | Tidak terlacak | `Belum ditetapkan` |

## 11. Kriteria selesai AKSAR-305

- [ ] Migration tiga tabel berjalan.
- [ ] Buku dan kopi dibuat dengan validasi.
- [ ] Pinjam mengisi pinjaman aktif dan status kopi.
- [ ] Kopi tidak tersedia `422`; pinjaman aktif kedua `422`.
- [ ] Peminjam tunggal divalidasi; relasi sekolah lain `404`.
- [ ] Kembali menutup pinjaman dan mengembalikan status kopi; kedua `422`.
- [ ] Daftar pinjaman filter ter-scope.
- [ ] Policy view/manage allow/deny benar.
- [ ] Semua check proyek lulus.

## 12. Rencana test

### 12.1 Package `operations`

File: `modules/operations/library_test.go`, package `operations_test`.

| Test | Isi |
| --- | --- |
| `TestCreateBook` | Tersimpan + daftar |
| `TestBookValidates` | Judul/ISBN |
| `TestBookDuplicateISBN` | `422` |
| `TestAddCopy` | Tersimpan |
| `TestCopyCodeUnique` | `422` |
| `TestCopyBookIsSchoolScoped` | `404` |
| `TestBorrowBook` | Pinjaman aktif + kopi borrowed |
| `TestBorrowUnavailableCopy` | `422` |
| `TestBorrowRequiresExactlyOneBorrower` | `422` |
| `TestBorrowBorrowerIsSchoolScoped` | `404` |
| `TestBorrowValidatesDueDate` | `422` |
| `TestReturnBook` | Loan returned + kopi available; kedua `422` |
| `TestReturnValidatesDate` | `422` |
| `TestLoansFilter` | Status + isolasi |
| `TestViewLibraryPolicy` | Allow/deny |
| `TestManageLibraryPolicy` | Allow/deny |

### 12.2 Test yang tidak dijalankan

- Reservasi, perpanjangan, denda, pembayaran, waiver, lost/damaged, digital, inventory, barcode print, laporan, audit, UI.

## 13. Rencana implementasi file

- `modules/operations/database/migrations/2026_12_14_005100_operations_create_library_books_table.go`
- `modules/operations/database/migrations/2026_12_14_005110_operations_create_library_copies_table.go`
- `modules/operations/database/migrations/2026_12_14_005120_operations_create_library_loans_table.go`
- `modules/operations/database/migrations/migrations.go`
- `modules/operations/models/library_book.go`
- `modules/operations/models/library_copy.go`
- `modules/operations/models/library_loan.go`
- `modules/operations/library.go`
- `modules/operations/library_test.go`
- `modules/operations/module.go` (tabel + permission)
- `policies/school.go`

## 14. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| Katalog field final dan klasifikasi | **`Belum ditetapkan`** | `library` v2 |
| Borrower type final dan kebijakan pinjam | **`Belum ditetapkan`** | `library` v2 |
| Reservasi/antrian/hold | **`Belum ditetapkan`** | `library` v2 |
| Perpanjangan dan batas pinjam | **`Belum ditetapkan`** | `library` v2 |
| Denda dan pembayaran | **`Belum ditetapkan`** | `student_fees_invoices` + `payments` |
| Lost/damaged/repair | **`Belum ditetapkan`** | `library` v2 |
| Buku digital dan lisensi | **`Belum ditetapkan`** | `file_documents` |
| Stocktaking/weeding/barcode | **`Belum ditetapkan`** | `library` v2 |
| Laporan dan ekspor | **`Belum ditetapkan`** | `reporting_analytics` |
| Audit dan retensi | **`Belum ditetapkan`** | `audit_logs` |
| UI/form | **`Belum ditetapkan`** | portal terkait |
