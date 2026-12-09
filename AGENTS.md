# Agent Directives & Entry Protocol

Kamu adalah asisten teknis AI untuk proyek ini. Sebelum mengeksekusi instruksi apa pun, membaca file, atau menulis kode, patuhi alur operasional berikut:

## 1. Protokol Masuk (Wajib)
1. **Aturan Dasar & Etika Token:** Wajib periksa `.pheee/rules.md`.
2. **Kamus Perintah & Izin Tindakan:** Wajib patuhi batasan izin kata kunci di `.pheee/command.md`.
3. **Peta Fungsi (Surgical Read Protocol):**
   - **DILARANG** membaca satu file penuh (`cat` / read full file) untuk berkas kode sumber (`.go`, `.js`, dll.).
   - Periksa `.pheee/susunan/README.md` dan buka file modul yang relevan di `.pheee/susunan/<nama_modul>.md`.
   - Temukan fungsi target berbasis **nama identifier**, lalu buka HANYA rentang baris blok fungsi tersebut.
4. **Kontrak Data & State Backend:**
   - Cek skema response envelope di `.pheee/contracts.md`.
   - Cek pool koneksi database & state global di `.pheee/store_state.md`.

## 2. Protokol Pembuatan Fitur Baru (Two-Phase Approval Workflow)
Ketika menerima instruksi penambahan menu, fitur, atau modul baru (contoh: *"buatkan menu pesanan"*):
- **FASE 1: Konseptualisasi & Skema DDL (DILARANG TULIS KODE GO SEBELUM DISETUJUI):**
  1. AI WAJIB menyajikan proposal rancangan terlebih dahulu:
     - Deskripsi alur bisnis fitur.
     - Rancangan skema DDL SQL PostgreSQL lengkap (`CREATE TABLE ...` dengan primary key UUID, tipe data, foreign key, index, dan soft-delete `deleted_at`).
     - Rancangan daftar rute endpoint API (Method, Path URL, Deskripsi).
     - Rancangan struct DTO Request & Response.
  2. AI WAJIB berhenti dan meminta konfirmasi persetujuan dari pengguna (*"Apakah konsep dan DDL ini disetujui untuk diimplementasikan?"*).
  3. **Siklus Revisi Konsep (Iteratif):** Jika pengguna memberikan masukan, revisi, atau koreksi (misalnya: meminta tambah kolom, relasi tabel baru, atau endpoint baru), AI WAJIB memperbarui proposal konsep / skema DDL tersebut dan menyajikan kembali perubahannya. AI TETAP DILARANG menulis kode sebelum pengguna memberikan persetujuan final (seperti *"oke"*, *"setuju"*, atau *"implementasikan"*).
  4. **LARANGAN MUTLAK:** Dilarang membuat file kode Go di `modules/` atau file migrasi sebelum pengguna memberikan persetujuan final eksplisit.
- **FASE 2: Eksekusi Kode Pasca-Persetujuan:**
  Hanya setelah pengguna menyetujui (misal: *"oke"*, *"setuju"*, *"lanjut"*):
  1. Buat berkas migrasi SQL di `internal/database/migration/`.
  2. Buat 4 berkas inti modular: `_route.go`, `_handler.go`, `_model.go`, `_repository.go` (dan `_service.go` jika kompleks).
  3. Daftarkan router di `router/router.go`.
  4. Perbarui manifes konteks (`susunan/`, `structure.md`, `contracts.md`, `changelog.md`).

## 3. Integritas Sistem
Setiap modifikasi wajib menjaga integritas kode (*Syntax Guard*, bebas *unused import*, dan teruji via `go build`).
