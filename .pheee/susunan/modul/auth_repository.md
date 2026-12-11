# Susunan Modul Bisnis: Auth Repository

- **Target File:** `modules/auth/auth_repository.go` (~121 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/auth/auth_repository.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Validasi gagal / data baru tidak tersimpan ke database** | `CreateUser` | `func CreateUser(ctx context.Context, ...` | Blok kurung kurawal fungsi `CreateUser` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetUserByEmail` | `func GetUserByEmail(ctx context.Conte...` | Blok kurung kurawal fungsi `GetUserByEmail` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `IsDomainAllowed` | `func IsDomainAllowed(ctx context.Cont...` | Blok kurung kurawal fungsi `IsDomainAllowed` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `hashToken` | `func hashToken(token string) string` | Blok kurung kurawal fungsi `hashToken` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `RevokeToken` | `func RevokeToken(ctx context.Context,...` | Blok kurung kurawal fungsi `RevokeToken` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `IsTokenRevoked` | `func IsTokenRevoked(ctx context.Conte...` | Blok kurung kurawal fungsi `IsTokenRevoked` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/auth/auth_repository.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
