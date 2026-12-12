---
title: "User Accounts & Authentication Implementation"
feature: "user_accounts_authentication"
slug: "user_accounts_authentication"
version: "v1"
status: "draft"
created_at: "2026-12-12T14:05:00Z"
updated_at: "2026-12-12T14:05:00Z"
document_type: "implementation_specification"
project: "aksara-schools"
product: "SaaS School Management System"
tenant_model: "school"
architecture: "shared_database_multi_tenant"
scope: "full_feature"
language: "id"
audience:
  - school_admin
  - platform_admin
  - teacher
  - student
  - parent
  - security
  - developer
priority: "high"
owner: "user"
requested_by: "user"
source: "user_brainstorming_request"
related_features:
  - multi_tenancy
  - roles_permissions
  - security_compliance
  - notifications
  - audit_logs
dependencies:
  - multi_tenancy
  - roles_permissions
tags:
  - authentication
  - accounts
  - sessions
  - identity
supersedes: null
superseded_by: null
change_summary: "Spesifikasi implementasi pertama user_accounts_authentication: login/logout password, verifikasi email, reset password, throttling, halaman Inertia, middleware guest/auth, kriteria selesai, dan rencana test untuk AKSAR-29 sampai AKSAR-32."
versioning_policy: "Do not overwrite; create v2/v3 for changes."
---

# User Accounts & Authentication — Implementation Specification v1

Spesifikasi ini menerjemahkan keputusan user pada `.caches/brainstromings/user_accounts_authentication/v1.md` menjadi rancangan implementasi untuk tugas AKSAR-29 sampai AKSAR-32.

## 1. Ringkasan

Tujuan fase ini:

1. Login password + remember me, logout, dan throttling login.
2. Verifikasi email wajib untuk route tenant terautentikasi.
3. Reset password lewat email.
4. Halaman Inertia milik modul `identity`: login, lupa password, reset password, verifikasi email.
5. Middleware guest-only dan auth sesuai kontrak nama route framework.
6. Test alur autentikasi, isolasi tenant, dan tidak ada kebocoran session.

Fase ini sengaja **tidak** membangun:

- Registrasi self-service.
- Invitation user dan bulk import.
- MFA (TOTP, backup codes, WebAuthn, OTP SMS/email) dan remember device.
- Lockout counter, device list, dan revoke session lain.
- Profil lengkap (telepon, foto, alamat, kontak darurat, bahasa, timezone user).
- SSO/SAML/OIDC, magic link, OTP, passkeys.
- API token dan personal access token.
- Penghapusan/anonymization akun, retensi, dan export data.
- Linking parent/student/teacher ke profil orang.
- Autentikasi platform admin.

Semua yang belum diputuskan ditandai **`Belum ditetapkan`**.

## 2. Sumber keputusan dan aturan kepatuhan

| Sumber | Dipakai untuk |
| --- | --- |
| `.caches/brainstromings/user_accounts_authentication/v1.md` | Metode login MVP, MFA sekolah, provisioning, role, siswa minor, profil, satu sekolah per user, email global |
| `.caches/brainstromings/roles_permissions/v1.md` + `implementation-v1.md` | Membership, permission, platform admin tanpa akses tenant |
| `.caches/brainstromings/multi_tenancy/v1.md` + `implementation-v1.md` | Tenant context, host resolution, membership gate |
| `.caches/brainstromings/database_schema/v1.md` | Kolom `users` dan tabel identity |
| `.caches/brainstromings/module_architecture/v1.md` | Kepemilikan modul, route name, middleware gate |
| `go.laravel.com v0.3.0` docs | `authentication.md`, `passwords.md`, `verification.md`, `rate-limiting.md`, `inertia.md`, `validation.md`, `testing.md` |

Aturan:

- Keputusan user pada `v1` tidak diubah spesifikasi ini.
- Setiap default teknis diberi label **DEFAULT TEKNIS**.
- Yang tidak diputuskan diberi label **`Belum ditetapkan`**.

## 3. Ruang lingkup dan fase

| Fase | Cakupan | Status |
| --- | --- | --- |
| AKSAR-29 | Spesifikasi ini | Dikerjakan |
| AKSAR-30 | Implementasi login/logout, verifikasi, reset, throttling, halaman, test dasar | Menunggu AKSAR-29 |
| AKSAR-31 | Test matrix autentikasi, tenant, session, dan check proyek | Menunggu AKSAR-30 |
| AKSAR-32 | Review kesiapan, risiko, readback | Menunggu AKSAR-31 |
| Fase lanjutan | MFA, invitation, bulk import, profil, lockout, SSO, API token, penghapusan akun | `Belum ditetapkan` |

## 4. Pemetaan fungsi

| ID | Fungsi | Komponen | Modul |
| --- | --- | --- | --- |
| F1 | Login password | `auth.Attempt`, handler `identity/auth` | `identity` |
| F2 | Logout + revoke session | `auth.Logout` | `identity` |
| F3 | Throttling login | `rate.Check`, `rate.Hit`, `rate.Clear` | `identity` |
| F4 | Verifikasi email | `auth.MustVerifyEmail`, `auth.SendVerificationLink`, `auth.VerifyEmail`, `auth.RequireVerifiedEmail` | `identity` |
| F5 | Reset password | `auth.SendResetLink`, `auth.ResetPassword` | `identity` |
| F6 | Halaman auth Inertia | `Identity/Auth/*` | `identity` |
| F7 | Guest-only page | `auth.RedirectIfAuthenticated` | `identity` |
| F8 | Route tenant wajib login + verified | `auth.Authenticate`, `auth.RequireVerifiedEmail` | `identity` |
| F9 | Membership tetap wajib | `RequireMembership` | `identity` |
| F10 | Session per host | Session cookie framework | `identity` |

## 5. Pengguna dan permission

| Pengguna | Dampak |
| --- | --- |
| Guest | Hanya halaman login/lupa/reset/verifikasi. |
| User terverifikasi | Dapat login dan masuk route tenant bila membership aktif. |
| User belum verifikasi | Login berhasil tetapi diarahkan ke `verification.notice` pada route tenant. |
| Member aktif | Tetap melewati permission check role (`roles_permissions`). |
| Platform admin | Tidak mendapat akses tenant tanpa membership; login platform `Belum ditetapkan`. |

Autentikasi bukan otorisasi: setelah login, route tenant tetap memeriksa membership dan permission.

## 6. Model dan data

### 6.1 `users`

Tidak ada kolom baru pada fase ini. Kolom yang ada sudah dipakai: `name`, `email` UNIQUE global, `email_verified_at`, `password`, `remember_token`.

Tambahan pada `models.User`:

```go
func (u User) HasVerifiedEmail() bool { return u.EmailVerifiedAt != nil }
func (u User) EmailForVerification() string { return u.Email }
```

Interface ini memenuhi `auth.MustVerifyEmail`.

Kolom profil (`phone`, `photo`, `locale`, `timezone`, `mfa_enabled`, `mfa_secret_encrypted`, `last_login_at`, `last_login_ip`, `status`, `failed_login_count`, `locked_until`) ditunda; status tiap field **`Belum ditetapkan`** sampai fase profil/MFA.

### 6.2 Session

- Framework session memakai cookie host-only, sehingga sesi pada `demo.example.com` tidak otomatis berlaku pada `sekolah-lain.example.com`. Ini memenuhi pemisahan tenant dasar.
- Berbagi session antar custom domain: **`Belum ditetapkan`** (sudah dicatat pada `multi_tenancy`).

### 6.3 Email global

- Satu email = satu akun global (`users.email` UNIQUE).
- Email yang sama tidak dapat menjadi akun kedua di sekolah lain.
- Membership tetap satu sekolah per user.

## 7. Route dan halaman

Route dimiliki modul `identity` di `modules/identity/routes.go`.

Framework menemukan beberapa halaman berdasarkan nama route persis, sehingga route berikut memakai nama kontrak framework dan dikecualikan dari prefix `identity.`:

| Method | Path | Name | Middleware |
| --- | --- | --- | --- |
| GET | `/login` | `login` | `auth.RedirectIfAuthenticated` |
| POST | `/login` | - | - |
| GET | `/home` | `home` | `auth.Authenticate` |
| POST | `/logout` | `identity.logout` | `auth.Authenticate` |
| GET | `/forgot-password` | `identity.password.request` | `auth.RedirectIfAuthenticated` |
| POST | `/forgot-password` | - | `middleware.ThrottlePerMinute(6)` |
| GET | `/reset-password/{token}` | `password.reset` | `auth.RedirectIfAuthenticated` |
| POST | `/reset-password` | - | `middleware.ThrottlePerMinute(6)` |
| GET | `/email/verify` | `verification.notice` | `auth.Authenticate` |
| GET | `/email/verify/{id}/{hash}` | `verification.verify` | `auth.Authenticate` |
| POST | `/email/verification-notification` | `identity.verification.send` | `auth.Authenticate`, throttle |

**DEFAULT TEKNIS:** nama kontrak framework dipakai persis karena `auth.Authenticate`, `auth.RedirectIfAuthenticated`, dan link email mencarinya berdasarkan nama. Route auth lain memakai prefix `identity.`.

Probe tenant `GET /account/school` berubah menjadi:

```go
route.Name("identity.").Middleware(
	platform.RequireTenant{},
	auth.Authenticate{},
	auth.RequireVerifiedEmail{},
	RequireMembership{},
	ShareAccess{},
	platform.ShareTenant{},
).Get("/account/school", ...).Name("account.school")
```

- Guest pada route tenant diarahkan ke `/login`.
- Route `/home` bernama `home` (authenticated) agar `auth.RedirectIfAuthenticated` dan redirect setelah login memiliki tujuan dengan path nyata; route root `/` tidak dinamai karena URL root tanpa trailing slash tidak cocok dengan route `/`.

### 7.1 Halaman Inertia

- `resources/js/modules/identity/pages/Auth/Login.tsx`
- `resources/js/modules/identity/pages/Auth/ForgotPassword.tsx`
- `resources/js/modules/identity/pages/Auth/ResetPassword.tsx`
- `resources/js/modules/identity/pages/Auth/VerifyEmail.tsx`

Halaman memakai `useForm`/`Form` Inertia, menampilkan `errors` per field, dan memakai palet yang sudah ada (`#FAF8F4`, `#1F1D1A`, Instrument Sans/Serif). Tidak ada branding sekolah pada fase ini.

## 8. Login

Form `LoginForm`:

```go
type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}
```

Aturan:

1. Validasi `Email` required + email, `Password` required.
2. Sebelum `auth.Attempt`, panggil `rate.Check` dengan key `login:{email}:{ip}` dan limit **DEFAULT TEKNIS** 5 per menit.
3. Jika melebihi limit, kembalikan `web.Fail` dari `*rate.TooManyAttemptsError` (`429`).
4. Panggil `auth.Attempt(r, email, password, remember)`.
5. Jika gagal, `rate.Hit` lalu `web.Fail` (validation error pada field email).
6. Jika berhasil, `rate.Clear` lalu `auth.RedirectIntendedRoute("home")`.
7. Pesan gagal login tidak membedakan email tidak ada vs password salah (pesan framework).
8. Login tidak menentukan tenant dari body/query. Tenant context tetap dari host.

## 9. Logout

- `POST /logout` hanya untuk user terautentikasi.
- `auth.Logout(r)` mencabut session; redirect ke `/login`.
- Logout dari device lain tidak dibangun (`Belum ditetapkan`).

## 10. Verifikasi email

- `auth.SendVerificationLink(r, user)` dipanggil setelah login bila belum verified dan oleh halaman notice (resend).
- Link verifikasi ditandatangani dan kedaluwarsa 60 menit (framework).
- `verification.verify` memanggil `auth.VerifyEmail[models.User](r)` lalu `auth.RedirectIntendedRoute("home")`.
- Link tidak valid → `403` (`auth.ErrInvalidVerificationLink`) atau pesan halaman.
- Halaman notice menampilkan tombol kirim ulang dan logout.
- Belum ada grace period; policy per role **`Belum ditetapkan`**.

## 11. Reset password

- Halaman lupa password mengirim `auth.SendResetLink[models.User](r, email)` lalu kembali dengan status.
- Halaman reset memuat `email`, `token`, `password`, `password_confirmation`.
- `auth.ValidateResetToken` dipakai saat menampilkan form bila memungkinkan; token tidak dikonsumsi.
- Submit memakai `auth.ResetPassword[models.User](r, email, token, password)` lalu redirect ke `login`.
- Password policy detail (panjang, complexity, breached check, history) **`Belum ditetapkan`**; fase ini memakai aturan framework/default minimal.
- Setelah reset, session lama tidak otomatis dicabut pada fase ini; revocation **`Belum ditetapkan`**.

## 12. Middleware dan nama route

| Middleware | Perilaku |
| --- | --- |
| `auth.RedirectIfAuthenticated` | User login diarahkan ke `dashboard`, lalu `home`, lalu `/`. |
| `auth.Authenticate` | Guest JSON `401`; browser redirect ke route `login` sambil menyimpan intended URL. |
| `auth.RequireVerifiedEmail` | User belum verified diarahkan ke `verification.notice`; JSON `403`. |
| `identity.RequireMembership` | User tanpa membership aktif `403`. |
| `identity.Permission{Key}` | User tanpa permission `403`. |

## 13. Rate limiting

- Login: `rate.Check`/`Hit`/`Clear`, key `login:{email}:{ip}`, **DEFAULT TEKNIS** 5 percobaan gagal per menit.
- Kirim reset link: `middleware.ThrottlePerMinute(6)` per route.
- Kirim ulang verifikasi: throttle **DEFAULT TEKNIS** 6 per menit.
- Lockout berbasis kolom user (`failed_login_count`, `locked_until`) **`Belum ditetapkan`**.
- Rate limit per tenant **`Belum ditetapkan`**.

## 14. Keamanan

- Password di-hash framework; tidak pernah dikirim ke frontend (`json:"-"`).
- Session ID dirotasi saat login oleh framework.
- CSRF aktif pada semua route web; form Inertia memakai token otomatis.
- Cookie aman mengikuti konfigurasi session framework.
- Login error tidak membocorkan keberadaan email.
- Intended URL hanya dari session framework, bukan query user.
- Tenant tidak pernah diambil dari body/query saat login atau verifikasi.
- Platform admin tanpa membership tetap ditolak tenant route.
- Redirect setelah login selalu divalidasi framework (same-host intended).

## 15. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Brute force login | Akun diambil alih | Throttle per email+IP, pesan generik |
| User menyamar lintas sekolah | Data bocor | Membership gate + permission + session host-only |
| Email enumeration | Privacy | Pesan login generik; reset selalu merespons netral |
| Session fixation | Hijack | Rotasi session oleh `auth.Attempt` |
| Link verifikasi dipalsukan | Email terverifikasi palsu | Signed URL + hash email framework |
| Reset token bocor | Akun diambil alih | Token framework + expiry + throttle |
| MFA belum ada | Password saja | MFA `Belum ditetapkan`; dicatat di review |
| Lockout belum ada | Throttle hanya per menit | Threshold lockout `Belum ditetapkan` |
| Profil user belum lengkap | Kontak darurat dll belum ada | Fase profil berikutnya |

## 16. Kriteria selesai AKSAR-30

- [ ] Route login/logout/forgot/reset/verify terdaftar dengan nama kontrak framework.
- [ ] Login valid redirect ke intended/home; kredensial salah mendapat error validasi.
- [ ] Login gagal dibatasi throttle.
- [ ] Logout mencabut session.
- [ ] User belum verified diarahkan ke `verification.notice` pada route tenant.
- [ ] Link verifikasi memverifikasi email.
- [ ] Reset password mengirim email dan mengubah password.
- [ ] Guest pada route tenant diarahkan ke `/login`.
- [ ] Member aktif tetap dapat membuka probe.
- [ ] Halaman Inertia tampil dan menampilkan error validasi.
- [ ] Semua check proyek lulus.

## 17. Rencana test

### 17.1 Feature test

File: `tests/feature/authentication_test.go`.

| Test | Skenario |
| --- | --- |
| `TestLoginPageRenders` | Guest `200`, user login redirect home |
| `TestLoginWithValidCredentials` | Redirect ke probe/intended |
| `TestLoginWithWrongPassword` | Error validasi, tetap guest |
| `TestLoginIsThrottled` | Percobaan gagal berulang → `429` |
| `TestLogoutRevokesSession` | Setelah logout route tenant redirect login |
| `TestUnverifiedUserRedirected` | User belum verified → `verification.notice` |
| `TestVerificationLinkVerifiesEmail` | Link dari email fake |
| `TestPasswordResetChangesPassword` | Email fake, token, password baru, login baru |
| `TestGuestTenantRouteRedirectsToLogin` | Probe tanpa user |
| `TestMemberReachesProbeAfterLogin` | Membership aktif + verified |

### 17.2 Test isolasi

| Test | Skenario |
| --- | --- |
| `TestLoginDoesNotSelectTenantFromBody` | Body `school_id` diabaikan |
| `TestSessionDoesNotCrossHosts` | Login di host A tidak membuka host B |
| `TestSameEmailCannotJoinTwoSchools` | Existing constraint |

### 17.3 Test yang tidak dijalankan

- MFA, invitation, bulk import, SSO, API token, device list, lockout.

## 18. Rencana implementasi file

- `modules/identity/routes.go`
- `modules/identity/handlers/auth/login.go`, `logout.go`, `password.go`, `verification.go`
- `modules/identity/forms/auth.go`
- `models/user.go` (`MustVerifyEmail`)
- `modules/identity/module.go` (route registration)
- `bootstrap/app.go` (bila share auth user diperlukan)
- `resources/js/modules/identity/pages/Auth/Login.tsx`, `ForgotPassword.tsx`, `ResetPassword.tsx`, `VerifyEmail.tsx`
- `tests/feature/authentication_test.go`

## 19. Keputusan terbuka

| Item | Status | Pemilik berikutnya |
| --- | --- | --- |
| MFA metode, recovery, remember device | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Password policy | **`Belum ditetapkan`** | `security_compliance` |
| Session duration/idle/concurrent | **`Belum ditetapkan`** | `security_compliance` |
| Lockout threshold | **`Belum ditetapkan`** | `security_compliance` |
| Invitation flow | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Profil user dan field sensitif | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| Registrasi self-service | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| SSO/SAML/OIDC | **`Belum ditetapkan`** | `user_accounts_authentication` v2 |
| API token | **`Belum ditetapkan`** | `api_webhooks` |
| Penghapusan/anonymization akun | **`Belum ditetapkan`** | `data_privacy` |
