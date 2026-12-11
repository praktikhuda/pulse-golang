# Susunan Modul Bisnis: User Repository

- **Target File:** `modules/user/user_repository.go` (~147 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/user/user_repository.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Validasi gagal / data baru tidak tersimpan ke database** | `CreateUser` | `func CreateUser(ctx context.Context, ...` | Blok kurung kurawal fungsi `CreateUser` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetUsers` | `func GetUsers(ctx context.Context, se...` | Blok kurung kurawal fungsi `GetUsers` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetUserByID` | `func GetUserByID(ctx context.Context,...` | Blok kurung kurawal fungsi `GetUserByID` (~20 baris) |
| **Perubahan data tidak terupdate / payload tidak valid** | `UpdateUser` | `func UpdateUser(ctx context.Context, ...` | Blok kurung kurawal fungsi `UpdateUser` (~20 baris) |
| **Gagal menghapus data / dependensi relasi mengunci** | `SoftDeleteUser` | `func SoftDeleteUser(ctx context.Conte...` | Blok kurung kurawal fungsi `SoftDeleteUser` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/user/user_repository.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
