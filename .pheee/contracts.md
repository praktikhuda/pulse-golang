# Data & API Contracts (.pheee/contracts.md)

Kontrak baku pertukaran data antara `pulse-nuxt` (client) dan `pulse-golang` (server).

---

## 1. Global Response Envelope

Semua endpoint REST di bawah `BASE_PATH` mengembalikan struktur seragam dari `pkg/response`:

```json
{
  "status": true,
  "message": "Operasi berhasil diproses",
  "data": {},
  "metadata": {}
}
```

- `status` (boolean): `true` sukses, `false` error.
- `message` (string): pesan ramah pengguna.
- `data` (object|array): payload utama. **Anti-Null Array Safety**: koleksi kosong wajib `[]`, bukan `null`.
- `metadata` (object, opsional): pagination (`page`, `limit`, `total`, `total_pages`).

### Helper pembentuk (`pkg/response`)

| Fungsi | Status HTTP | Kegunaan |
|---|---|---|
| `Success(c, data, msg...)` | 200 | Respons sukses umum |
| `Created(c, data, msg...)` | 201 | Setelah CREATE berhasil |
| `Paginated(c, data, total, page, limit, msg...)` | 200 | Daftar dengan pagination |
| `BadRequest(c, msg, detail...)` | 400 | Validasi payload gagal |
| `Unauthorized(c, msg...)` | 401 | Token tidak ada/invalid |
| `Forbidden(c, msg...)` | 403 | Hak akses kurang |
| `NotFound(c, msg...)` | 404 | Resource tidak ditemukan |
| `InternalError(c, msg, detail...)` | 500 | Kegagalan server |
| `CustomError(c, code, msg, detail...)` | custom | Kode status kustom |

---

## 2. Peta Endpoint

### 2.1 Auth - prefix `<BASE_PATH>/auth`
| Method | Path | Deskripsi |
|---|---|---|
| POST | `/auth/register` | Registrasi pengguna baru |
| POST | `/auth/login` | Login, mengembalikan JWT |
| GET | `/auth/verify` | Verifikasi token aktif |
| POST/GET | `/auth/logout` | Revoke token |

### 2.2 User - prefix `<BASE_PATH>/users` (butuh Bearer JWT)
| Method | Path | Deskripsi |
|---|---|---|
| POST | `/users/` | Buat pengguna |
| GET | `/users/` | Daftar pengguna (pagination + search) |
| GET | `/users/:id` | Detail pengguna |
| PUT | `/users/:id` | Perbarui pengguna |
| DELETE | `/users/:id` | Soft delete |

### 2.3 Relay - DI LUAR `BASE_PATH`, di-mount di root app
| Method | Path | Deskripsi |
|---|---|---|
| GET | `/` | Info gateway + daftar endpoint |
| GET | `/health` | Health check |
| GET | `/v1/models` | Daftar model (format OpenAI) |
| POST | `/v1/chat/completions` | Chat completions (stream & non-stream) |
| POST | `/chat/completions` | Alias tanpa prefix `v1` |
| GET | `/:scope/v1/models` | Model per scope/akun |
| POST | `/:scope/v1/chat/completions` | Chat per scope |
| ALL | `/api/quota` | Kuota akun upstream |
| ALL | `/api/accounts/add`, `/toggle`, `/delete` | Kelola akun upstream |
| GET | `/api/stats/overview` | Statistik ringkas |
| GET | `/api/stats/usage` | Pemakaian per jam (`?hours=`) |
| GET | `/api/stats/recent` | Log request terakhir (`?limit=`) |
| ALL | `/api/admin/login` | Login admin relay |
| GET | `/api/admin/me` | Profil admin |
| GET | `/auth/codex/start` | Mulai OAuth Codex |
| POST | `/auth/codex/callback` | Callback OAuth Codex |
| GET | `/auth/kiro/start` | Mulai OAuth Kiro |
| POST | `/auth/kiro/poll` | Polling OAuth Kiro |

---

## 3. Autentikasi

- **API bisnis (auth/user):** `Authorization: Bearer <JWT>` - HS256, secret `APP_SECRET`, middleware `internal/middleware/auth.go`. Token yang di-revoke dicek ke tabel `revoked_tokens`.
- **Relay admin:** `Authorization: Bearer <token-admin>` hasil `/api/admin/login` (kredensial `ADMIN_USERNAME` / `ADMIN_PASSWORD`).
- **Relay LLM (client):** konvensi OpenAI - `Authorization: Bearer <api-key>` + `base_url = https://ai.praktik.web.id/v1`.

---

## 4. Format Error Relay

```json
{ "error": { "type": "invalid_request_error", "message": "..." } }
```

Dihasilkan oleh `writeError(w, code, errType, message)` di `modules/relay/server.go`.

---

## 5. Catatan Kompatibilitas Frontend

- `useApi.js` (web) memakai `config.public.apiBase` -> API bisnis.
- `useRelayApi.js` (web) memakai `config.public.relayApiBase` -> gateway relay (`/api/stats/*`).
- `nuxt.config.js` mem-proxy `/api/admin/**` ke `127.0.0.1:3000` saat mode dev.
