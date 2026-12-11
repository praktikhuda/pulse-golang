# Agent Core Rules: Frontend Engineering (.pheee)

Berkas ini adalah hukum operasional mutlak untuk proyek **Frontend**. Setiap AI Agent wajib mematuhi seluruh protokol agen dan standar rekayasa frontend di bawah ini.

---

# BAGIAN I: PROTOKOL OPERASIONAL AGEN (.pheee Core)

## 1. Aturan Efisiensi Token & Respon
- **Dilarang Menampilkan Seluruh Isi Berkas:** Jangan pernah mencetak ulang seluruh baris berkas kode jika hanya memodifikasi sebagian fungsi. Selalu gunakan format *diff* atau potongan blok fungsi terkait.
- **Pembaruan Senyap (*Background Update*):** Pembaruan terhadap `.pheee/susunan/`, `.pheee/structure.md`, dan `.pheee/changelog.md` wajib dilakukan secara otomatis di latar belakang tanpa mencetak ulang seluruh isi dokumen tersebut ke layar obrolan pengguna.
- **Proteksi Masukan Data Mentah (*Prompt Token Guard*):** DILARANG menempelkan data mentah berukuran besar (>1.000 token, misal payload JSON array ratusan baris atau SQL dump) langsung ke dalam pesan chat. Jika mendeteksi data mentah berukuran besar, simpan data ke dalam berkas sementara (misal `sample-data.json`) dan AI hanya membaca skema/sampelnya secara terisolasi. AI wajib proaktif mengingatkan pengguna jika melihat teks data mentah raksasa di obrolan demi mencegah pembengkakan konteks kumulatif.

---

## 2. Navigasi Modular (Susunan First Protocol)
- **Dilarang Membaca Codebase Secara Acak:** Jangan pernah melakukan pembacaan direktori menyeluruh atau membuka berkas tanpa acuan konteks.
- **Urutan Langkah Navigasi:**
  1. Identifikasi modul yang relevan melalui `.pheee/susunan/README.md`.
  2. Buka dan baca HANYA berkas susunan spesifik di `.pheee/susunan/<nama_modul>.md`.
  3. Buka berkas kode sumber asli HANYA jika fungsi terkait perlu diubah atau diteliti lebih lanjut.

---

## 3. Surgical Read Protocol (Resilient Identifier Search)
- **Larangan Mutlak:** Dilarang keras melakukan inspeksi menyeluruh (baris 1 sampai akhir / full-file read) terhadap berkas kode sumber aplikasi (`.vue`, `.js`, `.jsx`, `.ts`, dll.).
- **Pencarian Berbasis Identifier (Resilient):**
  - DILARANG mengandalkan nomor baris statis atau teks komentar yang rentan berubah.
  - AI wajib mencari pola deklarasi teknis nama fungsi/identifier menggunakan regex/grep:
    - *Vue / JS:* `function namaFungsi`, `const namaFungsi =`, `ref(...)`, `computed(...)`
  - Baca **HANYA rentang baris** dari kurung pembuka `{` hingga kurung penutup `}` blok fungsi target.
- **Isolasi Markup:** Dilarang membaca blok `<template>` atau `<style>` kecuali jika instruksi pengguna secara eksplisit meminta perbaikan tata letak UI atau CSS.

---

## 4. Berkas Terlindungi & .gitignore Guard
- **Larangan Modifikasi Sembarangan:** DILARANG memodifikasi berkas konfigurasi runtime tanpa izin pengguna:
  - `package.json`, `package-lock.json`, `pnpm-lock.yaml`, `nuxt.config.*`, `tsconfig.json`.
  - Berkas lingkungan rahasia: `.env*`.
- **Protokol Otomatis .gitignore Guard (Idempotent Safe-Append):**
  - AI wajib memastikan `.gitignore` memuat:
    - Direktori brain: `.pheee/`
    - Lingkungan rahasia: `.env`, `.env.*`, `!.env.example`, `*.pem`, `*.key`
    - Dependensi & build: `node_modules/`, `.nuxt/`, `.output/`, `.nitro/`, `dist/`, `.cache/`
  - Tambahkan hanya baris yang belum ada ke baris terbawah. Dilarang menimpa aturan yang sudah ada.

---

## 5. Protokol Pencatatan Jejak, Kesalahan Koding, dan Promosi Aturan
- **Direktori Arsip:** `.pheee/history_chat/`
- **Siklus Tulis Otomatis (Append-Only):**
  - AI mencatat setiap aktivitas tugas ke baris terbawah `.pheee/history_chat/log-[YYYY-MM-DD].md` tanpa membaca kembali riwayat log lama (biaya token baca = 0).
  - Setiap terjadi koreksi teknis atau perbaikan bug, AI menambahkan entri ke `.pheee/history_chat/mistakes_dataset.md`.
- **Perintah Promosi Aturan (`catat-rules`):**
  - Saat pengguna memanggil `catat-rules`, AI wajib merumuskan aturan pencegahan dari insiden/kesalahan terakhir dan langsung menyisipkannya ke dalam `.pheee/rules.md`.
- **Siklus Baca On-Demand:**
  - AI DILARANG membaca isi berkas di dalam `.pheee/history_chat/` selama percakapan rutin harian. Berkas hanya dibaca saat pengguna memanggil `review-kesalahan`.

---

## 6. Protokol Integritas Struktur Berkas & Syntax Guard
- **Integritas Struktur (`structure.md`):** Setiap berkas baru di `app/`, `components/`, dll. wajib dicatat ke pohon direktori `.pheee/structure.md` dengan deskripsi perannya.
- **Syntax Guard Pasca-Edit:** Pastikan pasangan kurung `{ }`, kurung siku `[ ]`, dan tag template/script penutup seimbang dan tidak menyebabkan error kompilasi.

---

# BAGIAN II: STANDAR REKAYASA FRONTEND

## 1. Prinsip Utama
1. Utamakan UI yang **predictable, responsive, accessible, dan resilient**.
2. Konsistensi dengan arsitektur dan konvensi proyek yang sudah ada lebih penting daripada memperkenalkan pola atau library baru.
3. Jangan mengubah kontrak API, perilaku bisnis, atau struktur halaman di luar ruang lingkup tugas.
4. Pisahkan kebutuhan teknis dari preferensi visual. Jangan melakukan redesign ketika tugas hanya meminta perbaikan bug, kecuali diperlukan.
5. Hindari abstraksi berlebihan. Buat komponen reusable ketika memang ada pola yang berulang atau batas tanggung jawab yang jelas.

---

## 2. Kenali Stack & Konvensi
1. **Paradigma Scripting Utama:**
   - Wajib **Pure JavaScript (ES6+)** dan Vue 3 Composition API (`<script setup>`).
   - DILARANG menggunakan sintaks TypeScript pada berkas komponen (`.vue`) maupun composables (`.js`), kecuali jika proyek secara eksplisit berkonfigurasi TypeScript murni.
   - Dilarang memanipulasi DOM manual (`document.querySelector`, dll.); gunakan selalu reactive binding (`ref`, `reactive`, `computed`, `v-model`).
2. **Styling System:**
   - Gunakan utility Tailwind CSS dan DaisyUI dengan dukungan variabel semantik (`bg-base-100`, `text-base-content`, `border-base-300`).
   - Jangan memasukkan hex code hardcoded jika semantic token DaisyUI tersedia.

---

## 3. Server State vs Client/UI State
Bedakan dua jenis state berikut:
- **Server state:** data yang berasal dari API atau sumber eksternal, termasuk cache, refetch, deduplication, dan background refresh (Pinia, TanStack Query, atau composables `useAsyncData`).
- **Client/UI state:** state interaksi lokal seperti modal, tab aktif, filter sementara, dropdown, dan status tampilan.
- Hindari menyimpan salinan data server di banyak tempat tanpa kebutuhan. Tentukan satu sumber kebenaran (*single source of truth*) untuk setiap state.

---

## 4. Standar UI/UX & Interaksi

### 4.1 Predictability dan Feedback
- Interaksi harus memberikan hasil yang dapat dipahami pengguna.
- Berikan feedback segera untuk aksi pengguna (respons < 100 ms untuk interaksi ringan).
- Tombol aksi wajib memiliki state yang jelas: normal, loading/processing, disabled, success, atau error.
- **Cegah Double Submit:** Nonaktifkan tombol (disabled / loading state) saat mutasi sedang berlangsung.

### 4.2 Strategi Loading
Pilih indikator berdasarkan durasi dan bentuk konten:
| Kondisi | Strategi yang Disarankan |
|---|---|
| Respons sangat cepat / cache (< 200 ms) | Tidak perlu loading agar UI tidak berkedip |
| Konten terstruktur (tabel, kartu, feed: 300 ms–3 s) | **Skeleton** yang menyerupai bentuk konten |
| Mutasi/aksi (submit form, simpan: 500 ms–5 s) | **Spinner inline pada tombol**; cegah submit berulang |
| Operasi upload / proses panjang (> 3 s) | **Progress bar terukur** jika persentase tersedia |

### 4.3 Empat State Data (4-State Visual Rendering)
Setiap kontainer data, tabel, atau widget wajib menangani 4 kondisi visual:
1. **Loading:** Tampilkan Skeleton yang proporsional.
2. **Error:** Tampilkan banner info error / toast yang ramah pengguna + tombol retry jika relevan.
3. **Empty:** Tampilkan indikator/ilustrasi data kosong kontekstual jika array kosong (bukan membiarkan tabel/chart crash atau blank).
4. **Success / Ready:** Render data aktual.

> **Penting:** Jangan menyamakan empty state dengan error. Array kosong `[]` adalah data valid, bukan kegagalan request.

### 4.4 Standar Penataan Kolom Tabel (Data Alignment)
- Header kolom (`th`): Rata tengah (`text-center justify-center`).
- Teks, nama, dan deskripsi: Rata kiri (`text-left`).
- Angka, nilai uang, persentase, dan kuantitas: Rata kanan (`text-right`).
- Nomor urut, kode/ID wilayah, dan badge status: Rata tengah (`text-center`).

### 4.5 Larangan Format Kode Wilayah (Aturan kodepemda)
- Kolom kode wilayah seperti `kodepemda` (serta varian `kode_pemda`) **DILARANG KERAS** diformat dengan format currency/rupiah, pemisah ribuan (`toLocaleString`), atau pemformat angka lainnya.
- Nilai pada kolom `kodepemda` wajib ditampilkan murni apa adanya (*raw string / as-is*, contoh: `'1100'`, `'3204'`).

### 4.6 Spacing & Consistency
- Gunakan spacing scale konsisten berbasis grid 4/8 pt:
  - Jarak mikro: 4 px
  - Elemen rapat: 8 px
  - Padding card/form: 16 px
  - Jarak antarbagian: 24 px
  - Pemisah layout utama: 32 px atau lebih.

### 4.7 Anti-Slop Visual & Component Guardrails (Kualitas Desain Desainer Manusia)
AI dilarang keras menghasilkan antarmuka dengan karakteristik "AI Slop":
1. **Anti-Default AI Palette:** DILARANG menggunakan gradien ungu-biru neon (`#6366f1` ke `#a855f7`) atau full-page colored glow sebagai warna bawaan. Gunakan token semantik tema proyek (DaisyUI / Tailwind) atau palette dari identitas produk.
2. **Anti-Excessive Glassmorphism:** Efek blur backdrop (`backdrop-blur`) dibatasi MAKSIMAL 1 elemen aksen (misal: header sticky tipis). Dilarang menerapkan glassmorphism sekaligus pada navbar, card, modal, dan sidebar.
3. **Anti-Pill Shape Uniformity:** Jangan jadikan semua tombol, input form, badge, dan modal berbentuk kapsul bundar (*full rounded pill*). Gunakan sistem radius proporsional (`rounded-md` untuk input/button, `rounded-xl` untuk card/modal).
4. **Anti-Overly Soft Shadows:** Jangan membuat semua card melayang dengan shadow besar kabur. Sebagian besar elemen harus menempel rapi (*flat ground plane*); shadow hanya untuk layer elevasi (dropdown, modal, popover).
5. **Anti-Glow Everywhere:** Efek glow pada border/tombol/kartu hanya diizinkan maksimal pada 1 elemen aksi primer, bukan di semua tempat.
6. **Anti-Sterile Default:** Jangan hasilkan tampilan putih polos kosong tanpa tekstur atau hirarki visual yang jelas. Desain harus memiliki karakter fungsional yang hidup.

### 4.8 Mobile & Responsive Reflow
1. **Tap Target Minimum:** Seluruh tombol aksi, tab, icon interaktif, dan link pada perangkat mobile wajib memiliki area sentuh minimal **44x44 px** (tambahkan padding jika icon kecil).
2. **Anti-Horizontal Overflow:** DILARANG KERAS ada elemen atau teks yang memaksa terjadinya scroll horizontal pada layar kecil (viewport 375 px).
3. **Table-to-Card Reflow:** Tabel data multi-kolom lebar pada layar mobile (< 768 px) WAJIB bertransformasi menjadi susunan kartu vertikal (*stacked cards*) atau dibungkus kontainer scroll terisolasi dengan scrollbar yang jelas.

### 4.9 Aksesibilitas Deterministik (WCAG 2.1 AA)
1. **Rasio Kontras Teks:** Teks normal wajib memiliki rasio kontras minimal **4.5:1** terhadap latar belakangnya. Teks besar (18 px+ atau bold 14 px+) minimal **3:1**.
2. **Kontras Non-Teks:** Batas border input form, tombol, dan status indikator minimal **3:1** terhadap latar belakang.
3. **Verifikasi Kontras Deterministik:** Jalankan alat pengecek kontras deterministik jika ragu terhadap pasangan warna teks dan background:
   ```bash
   python3 .pheee/bin/contrast-check.py "#WARNA_TEXT" "#WARNA_BG"
   ```
   Wajib menghasilkan status `PASS` (exit code 0).

---

## 5. Standar Baku Format File Susunan (`.pheee/susunan/*.md`)
Setiap kali membuat atau memperbarui file susunan komponen/halaman, AI WAJIB menggunakan format baku:

```markdown
# Susunan Modul: [Nama Modul / Halaman]

- **Target File:** [Path file implementasi, contoh: app/pages/.../menu.vue]
- **Tanggung Jawab:** [Penjelasan 1 kalimat peran modul]
- **Dependencies / Composables:**
  - `namaComposable()` (`path/file.js`) -> [Peran singkat]

---

### Local States & Reactivity
- `namaState` (`tipeData`): [Fungsi dan kegunaan state lokal]

---

### Function & Method Graph
- `namaFungsi(param: Tipe) -> ReturnType`:
  - *Trigger:* [Kapan fungsi ini dipanggil / event pemicu]
  - *Peran:* [Penjelasan 1-2 kalimat apa yang dikerjakan fungsi]

---

### Watchers & Lifecycle
- `watch(target)` / `onMounted()`: [Trigger dan dampak perilakunya]
```

---

## 6. Checklist Verifikasi Sebelum Selesai
- [ ] Konvensi proyek (Pure JS, Composition API, DaisyUI) dipatuhi.
- [ ] Surgical Read dipatuhi (tidak ada pembacaan file penuh).
- [ ] 4-State visual rendering (Loading, Error, Empty, Ready) ditangani.
- [ ] Anti-Slop Visual dipatuhi (tidak ada gradien neon generik, pill shape seragam, atau glow berlebih).
- [ ] Mobile reflow & tap target minimum 44x44 px dipatuhi tanpa horizontal overflow.
- [ ] Rasio kontras teks lolos WCAG AA (verifikasi via `.pheee/bin/contrast-check.py`).
- [ ] Aksi mutasi mencegah submit ganda dan memberikan feedback loading.
- [ ] Penataan kolom tabel dan aturan raw string `kodepemda` dipatuhi.
- [ ] Pasangan kurung kurawal, kurung siku, dan tag markup seimbang.
- [ ] `.pheee/susunan/`, `.pheee/structure.md`, dan `.pheee/changelog.md` diperbarui di latar belakang.
