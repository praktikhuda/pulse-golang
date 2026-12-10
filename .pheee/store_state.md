# Database & Global State Registry (.pheee/store_state.md)

Sumber kebenaran untuk koneksi DB, state global, dan dependensi runtime.

---

## 1. Connection Pool PostgreSQL

- File: `internal/database/postgres.go`
- Registry global: `var PgxPool *pgxpool.Pool` (dipakai seluruh repository tanpa DI container)
- Init: `InitPostgres()` - membaca `POSTGRES_URL`, memanggil `pgxpool.New` lalu `Ping`. `log.Fatal` bila gagal.
- Teardown: `ClosePostgres()` - dipanggil saat graceful shutdown.
- **Aturan:** repository WAJIB memakai `database.PgxPool` langsung (raw SQL). Dilarang menambah ORM.
- **Guard:** bila `PgxPool == nil`, migrasi mengembalikan error, bukan panic.

## 2. Auto Migration

- File: `internal/database/migration.go` -> `RunMigrations(ctx, "./internal/database/migration")`
- Dikontrol oleh env `AUTO_MIGRATE` (`true`/`false`).
- Mekanisme: membuat tabel pelacak, memeriksa keberadaan tiap berkas migrasi, menjalankan yang belum ada di dalam transaksi.
- Berkas aktif saat ini: `0_setup.sql`, `1_users.sql`, `2_allowed_apps.sql`, `3_revoked_tokens.sql`, `4_files.sql`, `6_upload_sessions.sql`
- **CATATAN:** nomor `5_*` tidak ada. Jangan mengisi celah dengan file baru bernomor 5 tanpa alasan jelas; lanjutkan dari nomor terbesar +1.

## 3. MinIO / S3 State

- Client diinisialisasi di `internal/s3/`.
- Env: `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, `MINIO_USE_SSL`, `CDN_BASE_URL`.
- Mendukung multipart resumable upload + SSE progress (`internal/sse/`).

## 4. State Relay (in-memory)

- `modules/relay/config.go` -> `ConfigManager`: memuat akun upstream dari `credentials.json`; fallback ke env bila berkas tidak ada.
- `modules/relay/token_warmer.go` -> `TokenWarmer`: refresh token berkala (default interval 10 menit).
- `modules/relay/telemetry.go`: mencatat pemakaian (in/out token, durasi, status) untuk `/api/stats/*`.
- **Sifat:** state ini in-memory, hilang saat restart. Sumber persisten hanya `credentials.json`.

## 5. Environment Wajib (API)

| Kunci | Wajib | Keterangan |
|---|---|---|
| `APP_PORT` | ya | Port HTTP Fiber |
| `BASE_PATH` | ya | Prefix rute bisnis, mis. `/api/v1` |
| `APP_SECRET` | ya | Secret JWT HS256 |
| `MAX_UPLOAD_SIZE_MB` | ya | Batas body upload |
| `POSTGRES_URL` | ya | DSN pgx |
| `AUTO_MIGRATE` | ya | `true` untuk jalan otomatis |
| `MINIO_*` | kondisional | Diperlukan bila memakai modul storage |
| `ADMIN_USERNAME`, `ADMIN_PASSWORD` | ya (relay) | Login admin relay |
| `AISUB_TOKEN/URL`, `RISDEV_TOKEN/URL`, `RINSDEV_*` | ya (relay) | Akun upstream fallback |
| `RELAY_CLIENT_ID`, `RELAY_CLIENT_SECRET` | opsional | OAuth relay |

Nilai asli hanya ada di `.env` server; JANGAN dicetak ke chat.

## 6. Middleware Stack

| Middleware | File | Peran |
|---|---|---|
| `recover` | `main.go` | Anti-crash saat panic |
| `logger` | `main.go` | Access log + latensi |
| `cors` | `main.go` | CORS global |
| `Auth` | `internal/middleware/auth.go` | Validasi Bearer JWT + cek revoked |
| `Permission` | `internal/middleware/permission.go` | RBAC per rute |
| `Integrasi` | `internal/middleware/integrasi.go` | Integrasi antar-client |
