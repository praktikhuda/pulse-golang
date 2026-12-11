# Susunan Komponen Bersama: Auth & RBAC Middleware (Backend)

- **Target File:** `internal/middleware/auth.go` (~280 baris)
- **Tanggung Jawab:** Validasi token Bearer pada HTTP header, verifikasi klaim JWT, penanganan status expired, dan pencegahan akses role tidak sah (RBAC 403 Forbidden).

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Header / State Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Token valid tapi ditolak 401 Unauthorized** | `RequireAuth` | `func RequireAuth(` | Header `Authorization: Bearer` | Blok middleware `RequireAuth` (~30 baris) |
| **Token expired tidak menghasilkan pesan jelas** | `parseJWTToken` | `func parseJWTToken(tokenString` | `jwt.RegisteredClaims` | Blok helper `parseJWTToken` (~20 baris) |
| **User role `editor` ditolak padahal punya izin (403)** | `RequireRoles` | `func RequireRoles(roles ...string` | Context `c.Locals("user_role")` | Blok middleware `RequireRoles` (~25 baris) |
| **Context locals `user_id` bernilai kosong di handler** | `extractClaimsToContext` | `func extractClaimsToContext(` | `c.Locals("user_id", ...)` | Blok parser context (~15 baris) |
| **CORS preflight request (OPTIONS) terblokir auth** | `CorsAuthBypass` | `if c.Method() == fiber.MethodOptions` | Request Method `OPTIONS` | Blok bypass CORS (~10 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan gejala masalah auth pada tabel di atas.
2. Dapatkan `Signature Anchor` fungsi middleware.
3. Buka **HANYA rentang kurung kurawal fungsi tersebut** di `internal/middleware/auth.go`.
4. DILARANG membaca keseluruhan berkas middleware.
