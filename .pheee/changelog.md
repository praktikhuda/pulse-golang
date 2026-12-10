# Changelog Konteks Agent

Format: tanggal | aktor | perubahan

- 2026-12-10 | Hermes | Inisialisasi `.pheee/`: `rules.md`, `command.md`, `contracts.md`, `store_state.md`, `structure.md`, `susunan/README.md`, `changelog.md`. Dasar: pembacaan identifier `router/router.go`, `modules/*/_route.go`, `pkg/response`, `internal/database`, `helper/`, dan verifikasi `go build` (exit 0, arm64) + `go test ./modules/relay/...` (ok).

## 2026-12-10 — Perbaikan pra-deploy (regresi ditemukan saat uji)

Empat bug ditemukan lewat uji binary nyata, bukan asumsi. Semua sudah diperbaiki + diuji.

1. **nil-pointer panic** — `InitRelay` tetap memasang `TokenWarmer` dengan `cm == nil` saat `credentials.json` gagal dimuat; `WarmAll()` lalu panic di `GetAllAccounts`. Proses mati total.
   - Fix: guard `cm == nil` di `InitRelay` (server tetap hidup tanpa akun), guard di `WarmAll()`.
   - Uji: `RELAY_CREDENTIALS_PATH=/tmp/tidak-ada.json` → server hidup, `/health` 200 `degraded`, `/v1/models` 503.
2. **`/health` hilang** — `RelayServer.RegisterRoutes` mendaftarkan `GET /health` ke mux internal, tapi `RelayRoutes` tidak memount `/health` ke Fiber → 404. Produksi punya 200.
   - Fix: `r.Get("/", handler)` + `r.Get("/health", handler)`.
3. **Root `/` bukan JSON gateway** — Fiber memakai handler `main.go` ("Template Go Service up and running"), bukan `handleRoot` relay.
   - Fix: sama seperti #2, `/` diarahkan ke handler relay.
4. **`APP_PORT` ditimpa** — `loadDotEnv()` memakai `os.Setenv` tanpa cek, sehingga `APP_PORT=3000` dari `/home/samsul/relay/.env` menimpa env Swarm; container listen 3000 padahal published 8088.
   - Fix: `os.LookupEnv` guard — hanya set bila belum ada.
   - Tambahan: stack diberi `environment: APP_PORT=8088` eksplisit.

Hasil uji dengan kredensial asli: `/`, `/health`, `/v1/models`, `/api/stats/overview`, `/api/quota` → 200; **34 model** termuat; `go build` + `go vet` + `go test ./modules/relay/...` lolos.

## 2026-12-10 — Perbaikan login 405 & logout 404 (pulse-api 1.0.2)

Tiga bug berlapis, ditemukan dari laporan 405 di browser.

1. **Frontend memanggil path relatif** — `login.vue` memakai `fetch('/api/admin/login')`. Situs ini SSG; `routeRules.proxy` TIDAK aktif di build statis, sehingga nginx menerima POST ke file statis → **405**. `apiBase` sudah dideklarasikan tapi tidak dipakai.
   - Fix: `login.vue`, `auth.global.js`, `layout/default.vue` memakai `${relayApiBase}` absolut.
2. **Cookie admin host-only** — `SetCookie` tanpa `Domain` → cookie hanya untuk `ai.praktik.web.id`, tidak terkirim ke `pulse.praktik.web.id`. Login sukses tapi sesi tak terbaca.
   - Fix: `adminCookieDomain()` baca `ADMIN_COOKIE_DOMAIN` (`.praktik.web.id`), dipakai di login DAN logout (Domain harus sama agar cookie terhapus).
3. **`/api/admin/logout` tidak di-mount ke Fiber** — hanya ada di mux internal → **404**, sesi tidak pernah dihapus.
   - Fix: `r.All("/api/admin/logout", handler)` di `RelayRoutes`.

Verifikasi: login 200 → me 200 → logout 200 → me 401. Browser: login → `/dashboard`, logout → `/login`, akses `/dashboard` sesudahnya → `/login`.

CATATAN: `ADMIN_USERNAME`/`ADMIN_PASSWORD` TIDAK ada di `.env` maupun service env → kode memakai default hardcoded (`admin`/`admin123`). Ganti lewat env sebelum dipakai publik.
