# Master Agent Core Rules & Protocol (.pheee/rules.md)

Berkas ini adalah hukum operasional mutlak proyek **Pulse** (API Go). Setiap AI Agent wajib mematuhinya sebelum dan selama mengeksekusi instruksi pengguna.

---

## 1. Identitas & Batas Proyek

- Proyek: **Pulse API** — gateway relay LLM multi-provider + backend auth/user.
- Repo: `praktikhuda/pulse-golang` (repo terpisah dari `praktikhuda/pulse-nuxt`).
- Stack baku: **Go 1.25**, **Fiber v3**, **PostgreSQL via pgx/v5 (raw SQL, tanpa ORM)**, **MinIO S3**.
- Domain produksi relay: `ai.praktik.web.id` (port 8088). Dashboard: `pulse.praktik.web.id`.

## 2. Efisiensi Token & Surgical Read (WAJIB)

1. **DILARANG membaca satu berkas kode penuh** (`.go`, `.vue`, `.js`) dengan `cat` / read full.
2. Gunakan `grep -n` berbasis **nama identifier/fungsi**, lalu buka HANYA rentang baris fungsi tersebut.
3. Peta modul ada di `.pheee/susunan/README.md`. Baca itu dulu sebelum menyentuh kode.
4. Jangan pernah menyalin dump kode besar ke jawaban chat; laporkan path + rentang baris.

## 3. Two-Phase Approval Workflow (MUTLAK)

Saat menerima permintaan **fitur/menu/modul baru**:

- **FASE 1 — Konsep (DILARANG menulis kode Go):**
  1. Sajikan: alur bisnis, **DDL SQL PostgreSQL** lengkap (`CREATE TABLE`, PK UUID, FK, index, `deleted_at`), daftar rute endpoint (Method + Path + deskripsi), dan struct DTO Request/Response.
  2. **BERHENTI** dan minta persetujuan eksplisit.
  3. Jika pengguna merevisi, perbarui proposal dan minta persetujuan ulang. Tetap tanpa kode.
- **FASE 2 — Eksekusi (setelah persetujuan final):**
  1. Migrasi SQL di `internal/database/migration/`.
  2. 4 berkas inti: `_route.go`, `_handler.go`, `_model.go`, `_repository.go` (+ `_service.go` bila ada transaksi ACID multi-tabel).
  3. Daftarkan router di `router/router.go`.
  4. Perbarui `.pheee/` (`susunan/`, `structure.md`, `contracts.md`, `changelog.md`).

## 4. Integritas Kode (Syntax Guard)

- Wajib bebas *unused import* dan lolos `go build ./...` sebelum menyatakan selesai.
- Wajib lolos `go vet ./...`.
- Perubahan pada `modules/relay/` wajib diikuti `go test ./modules/relay/...`.
- Dilarang menambah dependensi baru tanpa persetujuan (mempengaruhi `go.mod`/`go.sum`).

## 5. Keamanan & Rahasia

- **DILARANG** mencetak nilai `.env`, `credentials.json`, `APP_SECRET`, token upstream, atau password ke chat/log.
- Untuk verifikasi, tampilkan hanya: nama kunci, jumlah baris, status terisi (`grep -c "^KEY=."`), atau hasil tersensor.
- `credentials.json` **tidak boleh** di-commit (sudah di `.gitignore`).
- Endpoint admin (`/api/admin/*`, `/api/accounts/*`) wajib di balik autentikasi admin.

## 6. Build & Runtime

- Binary produksi **wajib arm64** (`GOOS=linux GOARCH=arm64`). Node klaster semuanya aarch64.
- Binary x86-64 akan gagal dengan `Exec format error` — pernah terjadi pada image `ai-relay:latest`.
- Build lokal untuk verifikasi: `go build -o /tmp/<nama> .` lalu cek arsitektur dengan `readelf -h`.
- Jangan menaruh binary hasil build ke dalam repo (`.gitignore` sudah menutup `bin/`, `build/`, `dist/`).

## 7. Larangan Mutlak

- Dilarang mengubah `go.mod`/`go.sum` tanpa izin.
- Dilarang menghapus atau melemahkan middleware auth.
- Dilarang commit/push tanpa persetujuan eksplisit pengguna.
- Dilarang mengklaim "berhasil" tanpa bukti exit code 0 dari build/test.
