# Format Todolist Wajib

Format ini wajib untuk judul, deskripsi, subtugas, progres, + verification. Semua tugas memakai struktur sama. Jangan menambah bagian jika tidak ada isi. Tulis `Belum ditetapkan` untuk keputusan + metadata yang belum pasti. Jangan mengarang.

## Judul

**Format:** `[Verb] [objek] [konteks singkat]`

1. Bahasa Indonesia baku + EYD.
2. Satu hasil per tugas.
3. Singkat, jelas, spesifik, + to the point.
4. Mulai dengan kata kerja. Contoh `Buat`, `Perbaiki`, `Verifikasi`, `Perbarui`, `Uji`, `Dokumentasikan`, `Sederhanakan`.
5. Sebut objek + konteks. Contoh `Buat skill alur kerja Plane`, bukan `Skill`.
6. Jangan pakai emoji, tanda baca akhir, huruf kapital berlebihan, nama orang/project yang tidak perlu, atau kata `dan` bila tugasnya harus dipecah.
7. Nama produk + kode teknis seperti `Plane`, `OpenCode`, `school_id`, `Done`, + `In Progress` boleh tetap apa adanya.
8. Judul bahasa Inggris hanya bila quote nama resource atau permintaan user yang tidak perlu diterjemahkan.
9. Judul parent + child wajib unik + singkat. Child format `[Verb] [objek] [konteks]`, contoh `Tulis referensi format todolist`.
10. Hindari judul `Fix`, `Update`, `Task`, `Plane`, `Fitur`, `Implementasi`, `Perbaikan` tanpa objek.

**Contoh judul:** `Buat skill alur kerja Plane untuk semua tugas`

**Bukan:** `Plane`, `Skill baru`, `Fix skill`, `Buat skill + references + testing + dokumentasi`, `Buatkan semua yang perlu`.

## Deskripsi wajib

Tulis kalimat singkat + jelas. Satu kalimat satu informasi. Jangan menulis paragraf panjang. Jangan mengulang judul. Jangan memakai singkatan tanpa penjelasan. Jangan memakai istilah teknis jika tidak perlu.

Template HTML aman untuk `description_html`:

```html
<h2>Jenis Fitur</h2>
<p>...</p>
<h2>Fungsi</h2>
<p>...</p>
<h2>Alasan Kehadaan</h2>
<p>...</p>
<h2>Keputusan Brainstorming</h2>
<ul>
  <li>Sumber: <code>.caches/brainstromings/&lt;feature&gt;/&lt;version&gt;.md</code></li>
  <li>Keputusan: ...</li>
  <li>Belum ditetapkan: ...</li>
</ul>
<h2>Pengguna</h2>
<p>...</p>
<h2>Kriteria Selesai</h2>
<ul>
  <li data-checked="false">...</li>
</ul>
<h2>Konteks</h2>
<p>...</p>
<h2>Tugas Kecil</h2>
<ul>
  <li data-checked="false">...</li>
</ul>
<h2>Verifikasi</h2>
<ul>
  <li data-checked="false">...</li>
</ul>
<h2>Sumber</h2>
<p>...</p>
<h2>Risiko</h2>
<p>...</p>
<h2>Belum dijawab</h2>
<p>...</p>
```

### Field deskripsi + isi

| Bagian | Isi wajib |
| --- | --- |
| `Jenis Fitur` | Sebut fitur apa ini. Contoh `Skill`, `Halaman`, `API`, `Migration`, `Bug fix`, `Data`, `Dokumen`. |
| `Fungsi` | Jelaskan fungsi untuk apa. Sebut input + output + aksi jika relevan. |
| `Alasan Kehadaan` | Jelaskan kenapa fitur ini harus ada. Sebut masalah, risiko, + value. Jangan mengarang alasan. |
| `Keputusan Brainstorming` | Ringkas keputusan user + keputusan teknis + pilihan yang ditolak bila ada. Sertakan sumber version. |
| `Pengguna` | Sebut siapa yang memakai + siapa yang terdampak. Contoh school admin, teacher, registrar, platform admin, siswa, orang tua, developer, QA. |
| `Kriteria Selesai` | Checklist terukur. Tiap item satu hasil + cara cek. Jangan `selesai`, `oke`, `semua`, atau `ditest`. |
| `Konteks` | Singkatkan feature, version, repo, file relevan, constraint, dependency, permission, tenant scope, bahasa, + environment. |
| `Tugas Kecil` | List subtugas checklist + mapping ke Plane child work item bila ada. Satu item satu check. |
| `Verifikasi` | Perintah + check + skenario + hasil. Tulis hasil hanya setelah dijalankan. |
| `Sumber` | Path brainstorming + version, issue + PR + commit + file + reference terkait. |
| `Risiko` | Risiko real + mitigasi + blocker. Jangan menambah risiko hanya untuk mengisi. |
| `Belum dijawab` | Keputusan + metadata + check yang belum ditetapkan. |

## Subtugas

1. Pecah task besar jadi task kecil yang independent bila bisa.
2. Satu subtugas satu hasil.
3. Satu check per subtugas minimal.
4. Urutkan berdasarkan dependency. Child `parent` = work item parent id.
5. Tiap child wajib punya format deskripsi yang sama + kriteria selesai sendiri.
6. Jangan bikin subtugas `dan`; pecah.
7. Status parent `Done` hanya bila semua child required `Done` + kriteria parent terpenuhi.
8. Checklist di parent + child harus sinkron.
9. Jika Plane tidak support checklist + child tertentu, tetap gunakan checklist di `description_html` + catat `Belum didukung`.

Contoh checklist:

```html
<ul data-type="taskList">
  <li data-type="taskItem" data-checked="false"><p>Buat `SKILL.md` wajib.</p></li>
  <li data-type="taskItem" data-checked="false"><p>Tulis `references/todolist-format.md`.</p></li>
  <li data-type="taskItem" data-checked="false"><p>Jalankan check struktur skill.</p></li>
</ul>
```

## Status + progres

1. `Backlog` — belum disiapkan.
2. `Todo` — siap dikerjakan.
3. `In Progress` — sedang dikerjakan. Set saat mulai.
4. `Done` — semua kriteria + verification terpenuhi. Set saat selesai.
5. `Cancelled` — dibatalkan + alasan. Jangan pakai `Done`.
6. Blocked + `failed` + `partially completed` tidak ada state built-in. Simpan di komentar + `## Belum dijalankan` + `## Blocker`; jangan set `Done`. Gunakan `Cancelled` hanya bila cancel eksplisit.
7. Status bisa lain sesuai `state list`. Pakai UUID `state`, bukan nama. `state_group` read-only dari Plane.
8. Update hanya `state` saat transisi. Retrieve + verify.

## Contoh tugas lengkap

```html
<h2>Jenis Fitur</h2>
<p>Skill mandatory untuk alur kerja Plane.</p>
<h2>Fungsi</h2>
<p>Memastikan setiap tugas diperiksa di Plane + brainstorming, diformat konsisten, dipecah kecil, + statusnya diupdate.</p>
<h2>Alasan Kehadaan</h2>
<p>Mencegah tugas hilang, duplikat, format tidak konsisten, + status tidak akurat.</p>
<h2>Keputusan Brainstorming</h2>
<ul>
  <li>Sumber: user instruction + `.caches/brainstromings`.</li>
  <li>Semua tugas wajib metadata + judul + deskripsi + kriteria selesai.</li>
  <li>Jangan membuat Plane; hanya membuat skill + references.</li>
</ul>
<h2>Pengguna</h2>
<p>Semua AI coding agents + school admin + developer + QA yang memakai Plane.</p>
<h2>Kriteria Selesai</h2>
<ul>
  <li data-checked="false"><code>SKILL.md</code> ada + frontmatter valid.</li>
  <li data-checked="false">Semua references ada + format konsisten.</li>
  <li data-checked="false">Check struktur skill lulus.</li>
  <li data-checked="false">Tidak membuat work item Plane.</li>
</ul>
<h2>Konteks</h2>
<p>Repo Laravel for Go; skill project `.agents/skills/plane-workflow`; brainstorming `.caches/brainstromings`; Plane project `AksaraProject`.</p>
<h2>Tugas Kecil</h2>
<ul>
  <li data-checked="false">Tulis `SKILL.md`.</li>
  <li data-checked="false">Tulis `references/todolist-format.md`.</li>
  <li data-checked="false">Tulis `references/plane-metadata.md`.</li>
  <li data-checked="false">Tulis `references/plane-operations.md`.</li>
  <li data-checked="false">Tulis `references/brainstorming-context.md`.</li>
</ul>
<h2>Verifikasi</h2>
<ul>
  <li data-checked="false">Cek `SKILL.md`.</li>
  <li data-checked="false">Cek references.</li>
  <li data-checked="false">Cek `git diff --check`.</li>
</ul>
```
