# Susunan Modul Bisnis: Codex Oauth

- **Target File:** `modules/relay/codex_oauth.go` (~219 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/codex_oauth.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi generateRandomBase64URL mengalami kendala logika atau error saat dieksekusi** | `generateRandomBase64URL` | `func generateRandomBase64URL(n int) (...` | Blok kurung kurawal fungsi `generateRandomBase64URL` (~20 baris) |
| **Fungsi codexRedirectURI mengalami kendala logika atau error saat dieksekusi** | `codexRedirectURI` | `func codexRedirectURI(_ *http.Request...` | Blok kurung kurawal fungsi `codexRedirectURI` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `handleCodexOAuthStart` | `func (s *RelayServer) handleCodexOAut...` | Blok kurung kurawal fungsi `handleCodexOAuthStart` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `handleCodexOAuthCallback` | `func (s *RelayServer) handleCodexOAut...` | Blok kurung kurawal fungsi `handleCodexOAuthCallback` (~20 baris) |
| **Fungsi extractEmailFromJWT mengalami kendala logika atau error saat dieksekusi** | `extractEmailFromJWT` | `func extractEmailFromJWT(jwtToken str...` | Blok kurung kurawal fungsi `extractEmailFromJWT` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/codex_oauth.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
