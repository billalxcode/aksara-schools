---
name: plane-workflow
description: WAJIB untuk setiap pekerjaan. Sebelum, sedang, dan sesudah mengerjakan, periksa tugas Plane dan konteks brainstorming. Cari tugas; buat tugas baru bila belum ada. Buat todolist lengkap bahasa Indonesia, pecah tugas besar, sertakan metadata Plane, update status In Progress + Done, verifikasi hasil.
---

# Alur Kerja Plane Wajib

Skill ini **wajib dipatuhi sebelum, sedang, dan sesudah mengerjakan**. Tidak boleh dilewati karena tugas kecil, sudah jelas, sudah selesai, atau perlu cepat.

## Aturan inti

1. Semua judul dan deskripsi tugas wajib Bahasa Indonesia baku, singkat, jelas, dan to the point.
2. Format setiap tugas wajib konsisten. Baca `references/todolist-format.md`.
3. Tugas besar wajib dipecah menjadi subtugas kecil yang bisa diperiksa satu per satu.
4. Tugas baru wajib berisi judul, deskripsi lengkap, metadata Plane yang tersedia, konteks, keputusan, pengguna, kriteria selesai, dan verifikasi. Baca `references/plane-metadata.md`.
5. Jangan membuat tugas duplikat. Cari di Plane lebih dulu. Jika belum ada, buat tugas baru. Baca `references/plane-operations.md`.
6. Konteks fitur wajib dicari di `.caches/brainstromings`, lalu file brainstorming relevan dibaca. Baca `references/brainstorming-context.md`.
7. Jika tidak ada keputusan, tulis `Belum ditetapkan`. Jangan mengarang. Jangan membuat tugas Plane hanya karena skill ini; ikuti permintaan user dan batas aksi.
8. Jangan simpan secret, token, password, data sensitif, atau data yang tidak diperlukan di Plane.
9. Update Plane hanya field yang berubah. Sebelum update, retrieve keadaan terbaru agar field lain tidak tertimpa.
10. Tugas selesai hanya jika kriteria selesai terpenuhi dan hasilnya benar-benar diperiksa.

## Sebelum mengerjakan

1. **Cek Plane.**
   - Retrieve workspace terhubung.
   - Pilih `project_id`. Jika project tidak disebut dan hanya ada satu project, pakai project itu. Jika ada banyak, tanya user. Sertakan project identifier + name + id bila diketahui.
   - List project, member, state, label, work item type, custom property, module, cycle, milestone, attachment, link, relation, comment, + activity bila relevan + tersedia.
   - Cari existing work item dengan `search`, `list`, `retrieve`, `retrieve_by_identifier`, `external_id`, `external_source`, judul, parent, + `school_id` project metadata bila project memakai tenant. Cek archived + active jika perlu.
2. **Cari konteks brainstorming.**
   - Cari file `.caches/brainstromings/<feature>/v1.md`, `v2.md`, `v3.md`, + overview. Baca versi terbaru + `related_features`, `dependencies`, `supersedes`, `superseded_by`, `change_summary`.
   - Petakan fitur apa ini, fungsi, alasan kehadaan, keputusan user, keputusan teknis, pengguna, risiko, kriteria selesai. Simpan sumber + nama versi di deskripsi.
   - Jika file belum ada, cari nama lain + overview. Jika tetap tidak ada, tulis sumber belum ditemukan + keputusan belum ditetapkan. Jangan mengarang.
3. **Susun todolist.**
   - Buat judul utama + subtugas kecil. Satu subtugas satu hasil yang bisa dicek.
   - Isi metadata hanya bila benar + tersedia. Jangan mengarang. Field kosong ditulis `Belum ditetapkan`, `null`, atau diabaikan sesuai operasi Plane. UUID harus diresolve dari Plane.
   - Pilih assignee + label + type + estimate + priority + tanggal + cycle + module + milestone hanya jika sudah diketahui + relevan. Jangan membuat resource tambahan tanpa izin.
   - Pilih `external_source` + `external_id` stabil bila project memakai linkage, contoh `brainstorming` + `<feature>:<version>:<slug>`.
4. **Buat + set status.**
   - Jika user atau instruksi meminta membuat + mengerjakan + tugas belum ada, buat work item + child work items. Jangan membuat Plane hanya untuk meminta klarifikasi yang bisa dijawab sendiri.
   - Set `external_source`, `external_id`, `is_draft`, `parent`, `sort_order`, `description_html`, `priority`, `start_date`, `target_date`, + metadata lain hanya jika nilainya ada.
   - Retrieve ulang. Set `state` ke `In Progress`, atau `Todo`/`Backlog` jika belum mulai. Bila mulai sekarang, set `In Progress`.
   - Jika `start_date` kosong + project memakai tanggal, pakai tanggal hari ini hanya bila benar. Jangan mengarang `target_date`.

## Sedang mengerjakan

1. Kerjakan satu subtugas pada satu waktu. Satu `In Progress`. Lengkapi konteks + kriteria selesai sebelum mulai.
2. Retrieve work item terbaru sebelum setiap update. Kirim hanya field yang berubah.
3. Update checklist deskripsi + child work items. Jangan tandai selesai sebelum hasil + bukti ada.
4. Beri komentar progres singkat bila perlu: perubahan, blocker, test + result, next. Jangan membagi komentar per kata. Jangan mengaku selesai tanpa cek.
5. Jangan menghapus + menimpa histori, komentar, attachment, relation, custom property, label, assignee, cycle, module, milestone, + metadata lain milik user.
6. Jangan melakukan aksi tidak diminta. Jangan membuat Plane + mengubah repo + menjalankan perintah hard-to-undo tanpa izin.
7. Jika blocked + cannot finish, jangan `Done`. Simpan status `In Progress`, catat blocker + missing context + verification yang tidak dijalankan + next action. Gunakan `Cancelled` hanya jika user memutuskan cancel atau project memiliki policy.
8. Setiap kali tugas dikerjakan + selesai, status wajib diupdate. Saat mulai `In Progress`; saat selesai `Done`. Retrieve verifikasi.

## Sesudah mengerjakan

1. Jalankan check terkecil yang relevan + check project yang diperlukan. Bukti harus real. Jangan menulis test/check yang tidak dijalankan sebagai lulus.
2. Periksa diff + hasil + status + hidden failure + output + verification. Laporkan checks tidak dijalankan + checks gagal + sebab.
3. Pastikan semua checklist + child work items + kriteria selesai benar-benar terpenuhi. Tugas besar selesai hanya setelah subtugas selesai.
4. Update checklist + `## Verifikasi` + `## Hasil` + `## Belum dijalankan` + `## Keputusan` + `## Pengguna` + `## Sumber` + `## Kriteria Selesai` bila format project mengizinkan. Jaga format kanonik. Jangan menambah field Plane yang tidak ada; field tambahan hanya di deskripsi atau custom property yang sudah tersedia.
5. Update metadata hanya jika nilainya berubah + sudah diketahui. Jangan mengubah title + description user tanpa perlu; retrieve + merge.
6. Set `state` `Done`; `completed_at`, `updated_at`, `last_activity_at`, + `archived_at` biarkan Plane mengatur. Archive hanya jika diminta + status `Done`/`Cancelled`.
7. Retrieve ulang. Verifikasi `state_group` `completed`, checklist tercentang, metadata + verification benar, + tidak ada child `In Progress`. Laporkan `project`, `identifier`, `workitem_id`, perubahan + checks.

## References

- `references/todolist-format.md` — format judul, deskripsi, subtugas, verification, contoh.
- `references/plane-metadata.md` — semua metadata Plane + syarat nilai.
- `references/plane-operations.md` — operasi Plane + create + update + state + matching.
- `references/brainstorming-context.md` — cari + baca brainstorming + petakan keputusan.
