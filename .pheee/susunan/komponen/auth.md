# Susunan Komponen / Layanan: Auth

- **Target File:** `internal/middleware/auth.go` (~73 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `internal/middleware/auth.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `hashToken` | `func hashToken(token string) string` | Blok kurung kurawal fungsi `hashToken` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `Auth` | `func Auth(c fiber.Ctx) error` | Blok kurung kurawal fungsi `Auth` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `internal/middleware/auth.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
