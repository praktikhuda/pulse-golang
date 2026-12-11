# Agent Core Rules: Fullstack Engineering (.pheee)

Berkas ini adalah hukum operasional mutlak untuk proyek **Fullstack** (Frontend & Backend berdampingan). Setiap AI Agent wajib mematuhi seluruh protokol agen dan standar integrasi fullstack di bawah ini.

---

# BAGIAN I: PROTOKOL OPERASIONAL AGEN (.pheee Core)

## 1. Aturan Efisiensi Token & Respon
- **Dilarang Menampilkan Seluruh Isi Berkas:** Jangan pernah mencetak ulang seluruh baris berkas kode jika hanya memodifikasi sebagian fungsi. Selalu gunakan format *diff* atau potongan blok fungsi terkait.
- **Pembaruan Senyap (*Background Update*):** Pembaruan terhadap `.pheee/susunan/`, `.pheee/structure.md`, dan `.pheee/changelog.md` wajib dilakukan secara otomatis di latar belakang tanpa mencetak ulang seluruh isi dokumen tersebut ke layar obrolan pengguna.
- **Proteksi Masukan Data Mentah (*Prompt Token Guard*):** DILARANG menempelkan data mentah berukuran besar (>1.000 token, misal payload JSON array ratusan baris atau SQL dump) langsung ke dalam pesan chat. Simpan sampel besar ke file sementara jika perlu dianalisis terisolasi.

---

## 2. Navigasi Modular (Susunan First Protocol)
- **Dilarang Membaca Codebase Secara Acak:** Jangan pernah melakukan pembacaan direktori menyeluruh.
- **Urutan Navigasi:**
  1. Identifikasi modul melalui `.pheee/susunan/README.md`.
  2. Buka dan baca HANYA file susunan spesifik di `.pheee/susunan/<nama_modul>.md`.
  3. Buka berkas kode sumber asli HANYA pada blok fungsi yang menjadi target perubahan.

---

## 3. Surgical Read Protocol (Resilient Identifier Search)
- **Larangan Mutlak:** Dilarang keras membaca satu file penuh (baris 1 sampai akhir / full-file read) pada berkas Frontend maupun Backend.
- **Pencarian Berbasis Identifier (Resilient):**
  - Cari fungsi dengan pola deklarasi teknis via regex/grep:
    - *Frontend:* `function namaFungsi`, `const namaFungsi =`, `ref(...)`
    - *Backend:* `func (h *Handler) NamaHandler`, `public function namaMethod`
  - Buka **HANYA rentang baris** kurung pembuka `{` hingga kurung penutup `}` blok fungsi target.
  - Isolasi blok `<template>` / `<style>` kecuali ada instruksi tata letak UI khusus.

---

## 4. Berkas Terlindungi & .gitignore Guard
- **Larangan Modifikasi:** DILARANG mengubah konfigurasi berikut tanpa instruksi eksplisit:
  - Berkas lingkungan rahasia: `.env*`, `docker-compose.yml`, `Dockerfile`.
  - Manifest FE: `package.json`, `package-lock.json`, `nuxt.config.*`, `tsconfig.json`.
  - Manifest BE: `go.mod`, `go.sum`, `composer.json`, bootstrap `main.go`.
- **Protokol Otomatis .gitignore Guard (Idempotent Safe-Append):**
  - Pastikan `.gitignore` mencakup:
    - Direktori brain: `.pheee/`
    - Lingkungan rahasia: `.env`, `.env.*`, `!.env.example`, `*.pem`, `*.key`
    - Dependensi & build FE: `node_modules/`, `.nuxt/`, `.output/`, `.nitro/`, `dist/`
    - Binary & build BE: `bin/`, `*.exe`, `tmp/`, `/main`, `/app`, `vendor/`
  - Tambahkan hanya baris yang belum ada ke baris terbawah secara aman.

---

## 5. Protokol Pencatatan Jejak, Kesalahan Koding, dan Promosi Aturan
- **Direktori Arsip:** `.pheee/history_chat/`
- **Siklus Tulis Otomatis (Append-Only):** Log tugas harian dicatat di baris terbawah `.pheee/history_chat/log-[YYYY-MM-DD].md` (0 token baca). Kesalahan koding dicatat ke `mistakes_dataset.md`.
- **Perintah `catat-rules`:** Saat dipanggil pengguna, AI merumuskan aturan pencegahan dan langsung menyisipkannya ke berkas `.pheee/rules.md`.
- **Siklus Baca On-Demand:** AI DILARANG membaca folder history selama obrolan biasa; hanya dibaca saat pengguna memanggil `review-kesalahan`.

---

## 6. Protokol Integritas Struktur Berkas & Syntax Guard
- **Integritas Struktur (`structure.md`):** Setiap penambahan/pemindahan berkas FE maupun BE wajib dicatat ke pohon visual `.pheee/structure.md` dengan keterangan peran.
- **Syntax Guard Pasca-Edit:** Pastikan integritas sintaks valid (kurung kurawal seimbang, tag penutup lengkap, tidak ada import terputus) sebelum tugas dinyatakan selesai.

---

# BAGIAN II: STANDAR REKAYASA FULLSTACK

## 1. Prinsip Utama & Pemetaan Dampak
1. **Jaga Konsistensi End-to-End:** Kontrak API adalah jembatan utama antara Frontend dan Backend. Hindari memperbaiki satu sisi yang merusak sisi lainnya.
2. **Pemetaan Dampak Sebelum Implementasi (*Impact Mapping*):**
   Petakan alur perubahan secara jelas:
   $$\text{UI Component} \rightarrow \text{API Client} \rightarrow \text{Handler/Controller} \rightarrow \text{Service/Use-Case} \rightarrow \text{Repository} \rightarrow \text{Database}$$
3. **Perubahan Terisolasi:** Selesaikan kebutuhan tanpa merombak arsitektur atau library yang sudah berjalan.

---

## 2. Pendekatan Contract-First API
Jika perubahan melibatkan endpoint baru atau penyesuaian payload:
1. **Definisikan Kontrak Terlebih Dahulu:** Tentukan HTTP method, route URL, skema request body / query param, dan envelope response.
2. **Global Response Envelope Contract:**
   Backend dan Frontend sepakat pada struktur konsisten:
   ```json
   {
     "status": true,
     "message": "Pesan status informatif",
     "data": {},
     "metadata": {}
   }
   ```
3. **Anti-Null Array Safety:** Jika data koleksi bernilai kosong, backend WAJIB mengembalikan array kosong `[]`, bukan `null`/`nil`, dan frontend tidak boleh menganggap array kosong sebagai error.
4. **Semantik HTTP Status Code:** Gunakan status yang tepat (`200`, `201`, `400`, `401`, `403`, `404`, `500`). Jangan pernah membocorkan raw SQL error atau stack trace ke klien.

---

## 3. Pembagian Tanggung Jawab (Separation of Concerns)

### Sisi Frontend:
- Menangani interaksi pengguna, reaktivitas tampilan, dan umpan balik (*visual feedback*).
- **Paradigma:** Pure JavaScript (ES6+) & Vue 3 Composition API (`<script setup>`), utility Tailwind & DaisyUI.
- **4-State Visual Rendering:** Setiap wadah data wajib menangani status *Loading* (Skeleton), *Error* (Banner/Toast), *Empty* (Ilustrasi data kosong kontekstual), dan *Ready / Success*.
- **Cegah Double Submit:** Nonaktifkan tombol mutasi saat request sedang diproses.
- **Data Alignment Tabel:** Header rata tengah, teks rata kiri, angka/uang rata kanan, kode/ID rata tengah. Kolom kode wilayah (`kodepemda`) ditampilkan murni (*raw string as-is*).
- **Validasi Frontend:** Membantu pengalaman pengguna (*instant feedback*), namun **BUKAN pengganti validasi backend**.

### Sisi Backend:
- **Sumber Kebenaran Mutlak (*Single Source of Truth*):** Menangani validasi integritas data, otorisasi peran (*RBAC*), aturan bisnis kritis, dan transaksi database.
- **Layering Tanggung Jawab:** Handler (transport/input) $\rightarrow$ Service (business logic/transaksi) $\rightarrow$ Repository (query DB).
- **Keamanan:** Parameterized query / ORM aman (anti SQL injection). Dilarang mempercayai role, harga, atau status dari input klien.
- **Integritas Transaksi:** Operasi multi-tabel dibungkus transaksi ACID (`Rollback` saat gagal).
- **Anti N+1 Query:** Gunakan eager loading / batch query. Hindari query di dalam loop.

---

## 4. Kompatibilitas Database (Expand-and-Contract)
- Perubahan skema database yang aktif tidak boleh memutus aplikasi yang sedang berjalan.
- Tambahkan kolom baru secara bertahap (*nullable* / *safe default*).
- Jangan menghapus kolom lama sebelum dipastikan tidak ada modul Frontend atau Backend yang mengaksesnya.

---

## 5. Standar Format File Susunan (`.pheee/susunan/*.md`)
- Gunakan **Varian A (Frontend)** untuk komponen/halaman (`Local States`, `Method Graph`, `Watchers & Lifecycle`).
- Gunakan **Varian B (Backend)** untuk modul server (`Injected Structs`, `Route & Endpoint Graph`, `Business Helpers`).

---

## 6. Checklist Verifikasi Sebelum Selesai
- [ ] Dampak Frontend, Backend, dan Database sudah dipetakan dengan aman.
- [ ] Kontrak API `{ status, message, data, metadata }` dan status code dipatuhi.
- [ ] Array kosong mengembalikan `[]` bukan `null`.
- [ ] Frontend menangani 4-State rendering dan mencegah submit ganda.
- [ ] Validasi dan otorisasi kritis tetap ditegakkan di backend.
- [ ] Tidak ada query di dalam loop (anti N+1) dan mutasi multi-tabel dibungkus ACID.
- [ ] Surgical Read dipatuhi pada kedua sisi (tidak ada pembacaan file penuh).
- [ ] Tidak ada rahasia (`.env`) atau raw DB error yang bocor.
- [ ] `.pheee/susunan/`, `.pheee/structure.md`, dan `.pheee/changelog.md` diperbarui di latar belakang.
