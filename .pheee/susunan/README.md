# Peta Fungsi API (.pheee/susunan/README.md)

Indeks **Action-to-Function** untuk Surgical Read. Cari identifier di sini, lalu buka HANYA blok fungsi tersebut.

---

## Entry Point

| Aksi | File | Fungsi |
|---|---|---|
| Boot aplikasi, middleware, listen | `main.go` | `main()` |
| Registrasi seluruh rute | `router/router.go` | `SetupRouter(app)` |

## Modul: Auth

| Aksi | File | Fungsi |
|---|---|---|
| Daftar akun baru | `modules/auth/auth_handler.go` | `RegisterAuth` |
| Login (JWT) | `modules/auth/auth_handler.go` | `LoginAuth` |
| Cek token valid | `modules/auth/auth_handler.go` | `VerifyAuth` |
| Revoke token | `modules/auth/auth_handler.go` | `LogoutAuth` |
| Simpan user ke DB | `modules/auth/auth_repository.go` | `CreateUser` |
| Ambil user via email | `modules/auth/auth_repository.go` | `GetUserByEmail` |
| Cek domain diizinkan | `modules/auth/auth_repository.go` | `IsDomainAllowed` |
| Catat token dicabut | `modules/auth/auth_repository.go` | `RevokeToken` |
| Cek token dicabut | `modules/auth/auth_repository.go` | `IsTokenRevoked` |
| Daftar rute auth | `modules/auth/auth_route.go` | `AuthRoutes` |

## Modul: User

| Aksi | File | Fungsi |
|---|---|---|
| Buat pengguna | `modules/user/user_handler.go` | `CreateUserHandler` |
| Daftar pengguna | `modules/user/user_handler.go` | `GetUsersHandler` |
| Detail pengguna | `modules/user/user_handler.go` | `GetUserByIDHandler` |
| Perbarui pengguna | `modules/user/user_handler.go` | `UpdateUserHandler` |
| Hapus (soft delete) | `modules/user/user_handler.go` | `DeleteUserHandler` |
| Query daftar + total | `modules/user/user_repository.go` | `GetUsers` |
| Query detail | `modules/user/user_repository.go` | `GetUserByID` |
| Update kolom | `modules/user/user_repository.go` | `UpdateUser` |
| Soft delete | `modules/user/user_repository.go` | `SoftDeleteUser` |
| Daftar rute user | `modules/user/user_route.go` | `UserRoutes` |

## Modul: Relay (gateway LLM)

| Aksi | File | Fungsi |
|---|---|---|
| Bangun server relay | `modules/relay/server.go` | `NewRelayServer` |
| Pasang semua handler relay | `modules/relay/server.go` | `RegisterRoutes` |
| Handler root/`/` | `modules/relay/server.go` | `handleRoot` |
| Health check | `modules/relay/server.go` | `handleHealth` |
| Daftar model | `modules/relay/server.go` | `handleModels` |
| Chat completions utama | `modules/relay/server.go` | `handleChatCompletions` |
| Streaming OpenAI | `modules/relay/server.go` | `handleOpenAIStreaming` |
| Streaming Groq | `modules/relay/server.go` | `handleGroqStreaming` |
| Streaming Codex | `modules/relay/server.go` | `handleCodexStreaming` |
| Streaming Kiro | `modules/relay/server.go` | `handleKiroStreaming` |
| Tulis error JSON | `modules/relay/server.go` | `writeError` |
| Catat telemetri request | `modules/relay/server.go` | `recordLog` |
| Estimasi token | `modules/relay/server.go` | `estimateTokens` |
| Muat akun/kredensial | `modules/relay/config.go` | `ConfigManager` |
| Refresh token berkala | `modules/relay/token_warmer.go` | `TokenWarmer` |
| OAuth Codex | `modules/relay/codex_oauth.go` | - |
| OAuth Kiro | `modules/relay/kiro_oauth.go` | - |
| Login/profil admin | `modules/relay/admin_auth.go` | `handleAdminLogin`, `handleAdminMe`, `handleAdminLogout` |
| Statistik | `modules/relay/telemetry.go` | `handleApiStatsOverview/Usage/Recent` |
| Bridge tools | `modules/relay/tool_bridge.go` | - |
| Translasi format provider | `modules/relay/translator.go` | - |
| Daftar rute relay | `modules/relay/routes.go` | `RelayRoutes` |

## Infrastruktur

| Aksi | File | Fungsi |
|---|---|---|
| Init pool PG | `internal/database/postgres.go` | `InitPostgres` |
| Tutup pool PG | `internal/database/postgres.go` | `ClosePostgres` |
| Jalankan migrasi | `internal/database/migration.go` | `RunMigrations` |
| Envelope sukses | `pkg/response/response.go` | `Success` |
| Envelope paginated | `pkg/response/response.go` | `Paginated` |
| Envelope error | `pkg/response/response.go` | `BadRequest`, `Unauthorized`, `NotFound`, `InternalError`, `CustomError` |

## Helper

| Aksi | File | Fungsi |
|---|---|---|
| Generate JWT | `helper/jwt.go` | `GenerateToken` |
| Validasi JWT | `helper/jwt.go` | `ValidateToken` |
| Hash password | `helper/password.go` | `HashPassword` |
| Cek password | `helper/password.go` | `CheckPasswordHash` |
| Varian gambar (thumb/preview) | `helper/image.go` | `ProcessImageVariants` |
| Validasi MIME gambar | `helper/image.go` | `IsImageMimeType` |
| Format waktu lokal | `helper/time.go` | `LocalFormatTime` |
| Validator input | `helper/validator.go` | `NewValidator` |

---

## Aturan Pemakaian

1. Cari aksi di tabel, catat **file + nama fungsi**.
2. `grep -n "func NamaFungsi" <file>` untuk mendapat nomor baris.
3. Baca hanya blok `{ ... }` fungsi tersebut + import yang benar-benar dibutuhkan.
4. Jika aksi tidak ada di peta, tambahkan entri baru setelah selesai membaca.
