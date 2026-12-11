# Susunan Modul Bisnis: Auth Handler

- **Target File:** `modules/auth/auth_handler.go` (~172 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/auth/auth_handler.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `RegisterAuth` | `func RegisterAuth(c fiber.Ctx) error` | Blok kurung kurawal fungsi `RegisterAuth` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `LoginAuth` | `func LoginAuth(c fiber.Ctx) error` | Blok kurung kurawal fungsi `LoginAuth` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `VerifyAuth` | `func VerifyAuth(c fiber.Ctx) error` | Blok kurung kurawal fungsi `VerifyAuth` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `LogoutAuth` | `func LogoutAuth(c fiber.Ctx) error` | Blok kurung kurawal fungsi `LogoutAuth` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/auth/auth_handler.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
