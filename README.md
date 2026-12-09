# Template Go - API-Driven Modular Monolith

Boilerplate backend siap pakai berbasis **Golang (Go 1.22+)**, **Fiber v3**, **PostgreSQL (pgx/v5)**, dan **MinIO S3 Object Storage**. Dirancang khusus dengan arsitektur modular yang rapi, ramah AI Agent (*Hermes, Antigravity, Cursor*), dan siap produksi (*production-ready*).

---

## 🚀 Fitur Utama

- **Fiber v3 Framework:** Kinerja tinggi, routing cepat, dan konsumsi memori minimal.
- **PostgreSQL Connection Pool (`pgx/v5`):** Query raw SQL berkinerja tinggi tanpa overhead ORM (Bebas GORM).
- **Auto Database Migrations:** Menjalankan file SQL di `internal/database/migration/` otomatis saat aplikasi pertama kali menyala.
- **Production Resilience:**
  - `recover` middleware untuk menangani *panic* (Anti-Crash).
  - `logger` access middleware untuk memantau request dan latensi.
  - *Graceful Shutdown* dengan penangkap sinyal OS (`SIGINT`, `SIGTERM`).
- **Resumable Chunked Multipart Upload:** Unggah berkas besar ala Google Drive via MinIO Core API & progress streaming realtime via Server-Sent Events (SSE).
- **Response Envelope Terstandarisasi:** Kumpulan helper respons konsisten di `pkg/response` (`Success`, `Created`, `Paginated`, `BadRequest`, `NotFound`, `InternalError`).
- **Anti-Null Array Safety:** Jaminan array kosong `[]` (bukan `null`) saat data tidak ditemukan.
- **Two-Phase Approval Workflow:** Protokol terintegrasi untuk AI Agent saat membuat modul/fitur baru.

---

## 📁 Struktur Direktori

```text
template-go/
├── main.go                       # Entry point aplikasi Fiber, middleware, auto-migrate & graceful shutdown
├── .env.example                  # Template variabel lingkungan
├── go.mod                        # Go module manifest
├── go.sum                        # Checksum integritas dependensi
├── router/
│   └── router.go                 # Registrasi rute global seluruh modul
├── internal/                     # Infrastruktur & dependensi internal
│   ├── database/
│   │   ├── postgres.go           # Connection pool PostgreSQL (pgxpool)
│   │   ├── migration.go          # Auto-runner migrasi database SQL
│   │   └── migration/            # Berkas skema SQL (0_setup.sql, 1_users.sql, dll.)
│   ├── s3/                       # Client MinIO S3 SDK, multipart & presigned URL
│   ├── sse/                      # In-memory SSE Hub untuk realtime streaming event
│   ├── cache/                    # In-memory domain whitelist cache
│   └── middleware/               # Middleware Auth JWT, RBAC Permission, dan Integrasi
├── pkg/
│   └── response/                 # Standar respon JSON global & helper functions
├── helper/                       # Utility JWT, bcrypt password, image processor, & validator
├── modules/                      # Modul fitur bisnis (The 4 Core Pillars)
│   ├── auth/                     # Registrasi, Login, Verify JWT, Logout & SSO
│   ├── user/                     # CRUD Pengguna & Paginasi
│   ├── app/                      # Client Application & Domain SSO Whitelist
│   └── storage/                  # S3 Sync/Async Upload & Chunked Resumable Upload
├── konsep/                       # Dokumentasi arsitektur & panduan alur kerja
│   ├── standar_arsitektur_template_go.md
│   └── alur_pembuatan_menu_baru.md
└── .pheee/                       # Protokol & panduan konteks resmi untuk AI Agent
```

---

## 🛠️ Panduan Memulai Cepat (Quick Start)

### 1. Salin Konfigurasi Lingkungan
```bash
cp .env.example .env
```
Sesuaikan konfigurasi di `.env` (terutama `POSTGRES_URL` dan `APP_SECRET`).

### 2. Jalankan Server
```bash
go run main.go
```
*Database migration akan berjalan otomatis saat server start.*

---

## 🔄 Cara Mengubah Nama Modul Go (Saat Clone ke Proyek Baru)

Jika kamu mengklon template ini untuk proyek baru (misal: `toko-online`):

```bash
# 1. Edit nama module di go.mod
go mod edit -module toko-online

# 2. Ganti seluruh import 'auth/' menjadi 'toko-online/'
find . -type f -name "*.go" -exec sed -i 's|"auth/|"toko-online/|g' {} +

# 3. Verifikasi kompilasi
go build -v ./...
```

---

## 🧩 Komposisi 4 Pilar Modul (`modules/<nama_api>/`)

Setiap modul fitur wajib memiliki 4 berkas dengan pemisahan tanggung jawab yang tegas:
1. `_route.go`: Registrasi endpoint dan middleware binding.
2. `_handler.go`: HTTP controller, parsing payload, dan pemanggilan `pkg/response`.
3. `_model.go`: Struct DTO Request/Response dan representasi tabel database.
4. `_repository.go`: Query SQL langsung via `database.PgxPool`.
5. *(Kondisional)* `_service.go`: Dibuat jika ada transaksi database atomik multi-tabel (ACID) atau proses kompleks.

---

## 🤖 Bekerja dengan AI Agent (Hermes / Antigravity)

Proyek ini telah dilengkapi dengan direktif `AGENTS.md` dan `.pheee/rules.md`. Saat ingin membuat fitur baru:
1. Beri perintah: `"buatkan menu pesanan"`.
2. AI akan mengirimkan **Proposal Konsep & Skema DDL SQL terlebih dahulu**.
3. Kamu bisa mengoreksi/mengarahkan konsepnya (*Siklus Revisi Konsep*).
4. Setelah disetujui (*"oke, lanjut implementasikan"*), barulah AI menulis kode Go secara otonom.

Panduan lengkap: [konsep/alur_pembuatan_menu_baru.md](file:////wsl.localhost/Ubuntu-24.04/home/samsul/script/go/template-go/konsep/alur_pembuatan_menu_baru.md).
