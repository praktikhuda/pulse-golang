# Susunan Komponen / Layanan: Password

- **Target File:** `helper/password.go` (~17 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `helper/password.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi HashPassword mengalami kendala logika atau error saat dieksekusi** | `HashPassword` | `func HashPassword(password string) (s...` | Blok kurung kurawal fungsi `HashPassword` (~20 baris) |
| **Fungsi CheckPasswordHash mengalami kendala logika atau error saat dieksekusi** | `CheckPasswordHash` | `func CheckPasswordHash(password, hash...` | Blok kurung kurawal fungsi `CheckPasswordHash` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `helper/password.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
