# Struktur Projek API Pulse

```
pulse/api/
├── main.go                      # Entry: load .env, InitPostgres, Fiber + middleware, listen, graceful shutdown
├── go.mod (module "auth")       # Go 1.25, Fiber v3, pgx/v5, MinIO, JWT, imaging, webp
├── go.sum
├── .env.example                 # 12 kunci konfigurasi (lihat store_state.md)
├── AGENTS.md                    # Direktif agent: protokol masuk + two-phase approval
├── README.md                    # Panduan template Go modular monolith
│
├── router/
│   └── router.go                # Group(BASE_PATH) -> auth, user ; relay.RelayRoutes(app) di root
│
├── modules/
│   ├── auth/                    # 4 berkas: route, handler, model, repository
│   ├── user/                    # 4 berkas: route, handler, model, repository
│   └── relay/                   # 15 berkas gateway LLM multi-provider
│       ├── routes.go            # RelayRoutes(app) - daftar path
│       ├── server.go            # RelayServer, handle*, writeError, recordLog
│       ├── config.go            # ConfigManager, AccountConfig, muat credentials.json
│       ├── models.go            # DTO OpenAI-compatible request/response
│       ├── upstream.go          # Klien HTTP ke provider upstream
│       ├── translator.go        # Konversi format antar provider
│       ├── telemetry.go         # Statistik & log pemakaian
│       ├── token_warmer.go      # Refresh token berkala
│       ├── admin_auth.go        # Login/me/logout admin
│       ├── codex_oauth.go       # OAuth flow Codex
│       ├── kiro_oauth.go        # OAuth flow Kiro
│       ├── tool_bridge.go       # Jembatan function/tool calling
│       ├── public.go            # Helper publik
│       └── *_test.go            # relay_test.go, tool_bridge_test.go
│
├── internal/
│   ├── database/
│   │   ├── postgres.go          # PgxPool global, InitPostgres, ClosePostgres
│   │   ├── migration.go         # RunMigrations (tracker table + transaksi)
│   │   └── migration/           # 0_setup, 1_users, 2_allowed_apps, 3_revoked_tokens, 4_files, 6_upload_sessions
│   ├── middleware/              # auth.go (JWT), permission.go (RBAC), integrasi.go
│   ├── s3/                      # MinIO client, multipart, presigned URL
│   ├── sse/                     # In-memory SSE hub
│   └── cache/                   # Domain whitelist cache
│
├── pkg/
│   └── response/response.go     # Envelope standar: Success, Created, Paginated, error helpers
│
├── helper/                      # jwt.go, password.go, image.go, time.go, validator.go (+ test)
│
└── .pheee/                      # Protokol konteks agent (DI-GITIGNORE, hanya lokal)
    ├── rules.md                 # Hukum operasional
    ├── command.md               # Matriks izin per kata kunci
    ├── contracts.md             # Envelope + peta endpoint
    ├── store_state.md           # DB pool, migrasi, env wajib, middleware
    ├── structure.md             # Berkas ini
    ├── changelog.md             # Catatan perubahan
    └── susunan/README.md        # Indeks Action-to-Function
```

## Alur Request

```
Client
  │
  ├─ /<BASE_PATH>/auth/*   -> AuthRoutes   -> handler -> repository -> PgxPool
  ├─ /<BASE_PATH>/users/*  -> UserRoutes   -> Auth middleware -> handler -> repository -> PgxPool
  └─ /*                    -> RelayRoutes  -> RelayServer.handle* -> upstream provider
```

## Catatan

- `module` di `go.mod` bernama `auth` (warisan template) — **bukan** `pulse`. Import internal memakai prefix `auth/`.
- `.pheee/` di-gitignore di kedua repo, jadi dokumentasi ini hanya hidup di server/working copy.
- Relay di-mount di root `app`, bukan di `BASE_PATH`; API bisnis di dalam `BASE_PATH`.
