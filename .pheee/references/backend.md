# Agent Core Rules: Backend Engineering (.pheee)

Berkas ini adalah hukum operasional mutlak untuk proyek **Backend**. Setiap AI Agent wajib mematuhi seluruh protokol agen dan standar rekayasa backend di bawah ini.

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
- **Larangan Mutlak:** Dilarang keras melakukan inspeksi menyeluruh (baris 1 sampai akhir / full-file read) terhadap berkas kode sumber aplikasi (`.go`, `.php`, `.js`, dll.).
- **Pencarian Berbasis Identifier (Resilient):**
  - DILARANG mengandalkan nomor baris statis atau teks komentar yang rentan berubah.
  - AI wajib mencari pola deklarasi teknis nama fungsi/identifier menggunakan regex/grep:
    - *Golang (Fiber/Standard):* `func (h *Handler) NamaHandler`, `func (s *Service) NamaMethod`, `func NamaFungsi`
    - *PHP (Laravel):* `public function namaMethod`, `function namaFungsi`
    - *Node.js:* `exports.namaHandler`, `async function namaHandler`, `const namaHandler =`
  - Baca **HANYA rentang baris** dari kurung pembuka `{` hingga kurung penutup `}` blok fungsi target.

---

## 4. Berkas Terlindungi & .gitignore Guard
- **Larangan Modifikasi Sembarangan:** DILARANG memodifikasi berkas bootstrap utama atau manifest dependency tanpa izin pengguna:
  - `go.mod`, `go.sum`, `composer.json`, `composer.lock`, serta bootstrap server utama (`main.go`).
  - Berkas lingkungan rahasia: `.env*`, `docker-compose.yml`, `Dockerfile`.
- **Protokol Otomatis .gitignore Guard (Idempotent Safe-Append):**
  - AI wajib memastikan `.gitignore` memuat:
    - Direktori brain: `.pheee/`
    - Lingkungan rahasia: `.env`, `.env.*`, `!.env.example`, `*.pem`, `*.key`
    - Binary & build Golang/Backend: `bin/`, `*.exe`, `*.exe~`, `*.dll`, `*.so`, `*.dylib`, `/main`, `/app`, `tmp/`, `vendor/`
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
- **Integritas Struktur (`structure.md`):** Setiap berkas handler, service, model, atau modul baru wajib dicatat ke pohon direktori `.pheee/structure.md` lengkap dengan keterangan perannya.
- **Syntax Guard Pasca-Edit:** Pastikan pasangan kurung `{ }`, import packages tidak ada yang *unused*, dan tidak ada error kompilasi/syntax sebelum menyatakan selesai.

---

# BAGIAN II: STANDAR REKAYASA BACKEND

## 1. Prinsip Utama
1. Utamakan **correctness, security, consistency, observability, dan maintainability**.
2. Pertahankan kontrak API dan perilaku bisnis yang sudah digunakan klien.
3. Pisahkan transport/HTTP, business logic, akses data, dan infrastruktur sesuai kompleksitas proyek.
4. Jangan memaksakan arsitektur atau library baru jika pola proyek yang ada sudah memadai.
5. Jangan mengubah perilaku yang tidak diminta sebagai efek samping dari perbaikan.

---

## 2. Layering dan Tanggung Jawab
Gunakan pemisahan tanggung jawab yang jelas:

| Layer | Tanggung Jawab Utama |
|---|---|
| **Transport / Handler / Controller** | Menerima request HTTP, validasi format input transport, memanggil service/use-case, dan membentuk HTTP response |
| **Service / Use Case** | Menjalankan aturan bisnis inti, orkestrasi proses, validasi kontekstual, dan transaksi database |
| **Repository / Data Access** | Mengelola query database (GORM/SQL murni), persistensi data, dan storage |
| **Storage / Infrastructure** | Menyediakan implementasi koneksi DB pool, Redis/Cache, file storage, dan client layanan pihak ketiga |

**Ketentuan:**
- Handler tidak boleh menjadi tempat business logic yang kompleks.
- Hindari menaruh SQL/query database langsung di handler jika proyek memiliki repository/data-access layer.
- Service tidak boleh bergantung pada objek transport/HTTP (misal `*fiber.Ctx` atau `Request`).
- Untuk modul sederhana, jangan membuat lapisan kosong yang berlebihan.

---

## 3. API Contract & HTTP Standards

### 3.1 Global Return Envelope Contract
Backend WAJIB konsisten mengembalikan struktur JSON standar:
```json
{
  "status": true,
  "message": "Deskripsi respon yang informatif",
  "data": {},
  "metadata": {}
}
```

### 3.2 Anti-Null Array Safety
- Jika hasil query data koleksi/tabel bernilai kosong, backend **WAJIB mengembalikan array kosong `[]`**, BUKAN `null` atau `nil`.
- Ini mencegah aplikasi Frontend mengalami runtime crash saat melakukan iterasi (`.map()` atau `v-for`).

### 3.3 Semantik HTTP Status Code
Gunakan status code sesuai konvensi RESTful:
- `200 OK`: Transaksi/query berhasil.
- `201 Created`: Entitas baru berhasil dibuat.
- `400 Bad Request`: Kegagalan validasi payload atau parameter klien.
- `401 Unauthorized`: Kegagalan otentikasi (token tidak valid / expired).
- `403 Forbidden`: Tidak memiliki hak akses (role tidak mencukupi).
- `404 Not Found`: Resource target tidak ditemukan.
- `500 Internal Server Error`: Kesalahan internal server/database. **DILARANG membocorkan raw SQL error atau stack trace ke klien publik.**

---

## 4. Validasi & Keamanan Input
- Validasi input pada batas masuk sistem sebelum diproses lebih jauh.
- Jangan pernah mempercayai input dari client, termasuk ID, role, harga, status, atau nilai finansial.
- Gunakan **parameterized query** atau mekanisme aman dari ORM (GORM/Eloquent); hindari penggabungan string SQL mentah (*raw string concatenation*).
- Jangan mengembalikan data sensitif (password hash, secret key) ke response klien.
- Dilarang mencatat password, token, atau secret ke log.

---

## 5. Business Logic & Transaksi ACID
- Tempatkan aturan bisnis pada service/use-case.
- Operasi mutasi yang melibatkan lebih dari satu tabel atau langkah wajib dibungkus dalam **transaksi database (ACID)**.
- Tentukan batas transaksi secara eksplisit dan hindari transaksi yang terlalu panjang.
- Pastikan kegagalan di tengah proses melakukan `Rollback` sempurna agar tidak meninggalkan data parsial/korup.
- Untuk mutasi finansial atau mutasi kritis, pertimbangkan idempotency key.

---

## 6. Database & Query Performance
- **Cegah Masalah N+1:** Gunakan batch query, join, eager loading (`Preload`), atau strategi lain yang efisien.
- **Select Kolom Tertentu:** Hindari `SELECT *` untuk tabel dengan banyak kolom atau data biner besar jika hanya butuh beberapa field.
- **Pagination Wajib:** Gunakan pagination (`limit` & `offset` atau cursor) untuk koleksi data yang berpotensi membesar.
- **Index Awareness:** Pastikan filter, foreign key join, dan sort memanfaatkan index database yang tepat.
- Hindari menjalankan query di dalam loop (`for/foreach`) jika dapat digabung menjadi satu query `IN (...)`.

---

## 7. Database Migration (Expand-and-Contract)
Untuk perubahan skema database produksi:
1. Tambahkan kolom/tabel baru secara kompatibel (*nullable* atau memiliki *default value* yang aman).
2. Hindari menghapus atau mengganti nama kolom yang masih dibaca oleh versi aplikasi aktif.
3. Migrasikan data secara bertahap dan terverifikasi sebelum menghapus skema usang.

---

## 8. Structured Logging & Observability
- Gunakan structured logging (JSON) dengan konteks yang jelas:
  ```json
  {
    "timestamp": "2026-11-11T10:00:00Z",
    "level": "error",
    "service": "api-service",
    "trace_id": "req-trace-uuid",
    "duration_ms": 45,
    "message": "Gagal memproses transaksi",
    "error": "database deadlock"
  }
  ```
- Sertakan *Trace / Request ID* untuk memudahkan pelacakan antar-layer.

---

## 9. Standar Baku Format File Susunan (`.pheee/susunan/*.md`)
Setiap kali membuat file susunan modul backend, AI WAJIB menggunakan format baku Varian B:

```markdown
# Susunan Modul: [Nama Handler / Service]

- **Target File:** [Path file implementasi, contoh: modules/user/user_handler.go]
- **Tanggung Jawab:** [Penjelasan 1 kalimat peran modul backend]
- **Dependencies & Injected Structs:**
  - `db *gorm.DB` -> [Koneksi database]
  - `repo UserRepository` -> [Akses repositori data]

---

### Route & Endpoint Graph
- `METHOD /path/route -> NamaHandler(param) -> ReturnType`:
  - *Request DTO:* [Struct/tipe payload request body atau query param]
  - *Response DTO / Status:* [Envelope response dan HTTP status code]
  - *Peran:* [Alur validasi, eksekusi logic, dan return]

---

### Business Logic & Helper Functions
- `namaHelper(param: Tipe) -> ReturnType`: [Peran kalkulasi/transformasi internal]
```

---

## 10. Checklist Verifikasi Sebelum Selesai
- [ ] Kontrak response konsisten `{ status, message, data, metadata }`.
- [ ] Koleksi data kosong mengembalikan array kosong `[]`, bukan `null`.
- [ ] Surgical Read dipatuhi (tidak ada pembacaan satu file penuh).
- [ ] Input divalidasi dan query menggunakan parameterized / ORM aman.
- [ ] Tidak ada query di dalam loop (anti N+1).
- [ ] Mutasi multi-tabel dibungkus transaksi ACID (`Begin`, `Commit`, `Rollback`).
- [ ] Tidak ada password, secret, atau raw DB error bocor ke response atau log.
- [ ] `.pheee/susunan/`, `.pheee/structure.md`, dan `.pheee/changelog.md` diperbarui di latar belakang.
