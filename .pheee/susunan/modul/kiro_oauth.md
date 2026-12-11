# Susunan Modul Bisnis: Kiro Oauth

- **Target File:** `modules/relay/kiro_oauth.go` (~198 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/kiro_oauth.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi postJSON mengalami kendala logika atau error saat dieksekusi** | `postJSON` | `func postJSON(url string, payload any...` | Blok kurung kurawal fungsi `postJSON` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `handleKiroOAuthStart` | `func (s *RelayServer) handleKiroOAuth...` | Blok kurung kurawal fungsi `handleKiroOAuthStart` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `handleKiroOAuthPoll` | `func (s *RelayServer) handleKiroOAuth...` | Blok kurung kurawal fungsi `handleKiroOAuthPoll` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/kiro_oauth.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
