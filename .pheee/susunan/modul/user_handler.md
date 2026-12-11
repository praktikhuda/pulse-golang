# Susunan Modul: User Handler & Service (Backend)

- **Target File:** `internal/modules/user/user_handler.go` (~350 baris)
- **Tanggung Jawab:** Menerima request HTTP terkait user, validasi payload DTO, orkestrasi service profil & akun, dan mengembalikan response envelope standar.
- **Dependencies & Injected Structs:**
  - `db *gorm.DB` -> Koneksi pool database
  - `repo UserRepository` -> Akses repositori persistensi data
  - `hasher PasswordHasher` -> Hash & verifikasi password bcrypt

---

### 🗺️ Peta Navigasi Endpoint & Kasus Masalah (Action-to-Function Table)

| Endpoint / Gejala Masalah | Fungsi Target | Signature Anchor | Layer / DTO Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **`POST /api/users` (Validasi payload gagal / 400 Bad Request)** | `CreateUser` | `func (h *UserHandler) CreateUser(` | `dto.CreateUserRequest` | Blok handler `CreateUser` (~25 baris) |
| **`GET /api/users` (List user kosong return `null` bukan `[]`)** | `GetUsersList` | `func (h *UserHandler) GetUsersList(` | `UserRepository.FindAll` | Blok handler `GetUsersList` (~30 baris) |
| **`GET /api/users/:id` (User tidak ditemukan harus 404)** | `GetUserDetail` | `func (h *UserHandler) GetUserDetail(` | `c.Params("id")` | Blok handler `GetUserDetail` (~20 baris) |
| **Password tidak cocok tapi pesan response ambigu** | `ValidateCredentials` | `func (s *UserService) ValidateCredentials(` | `bcrypt.CompareHash` | Blok fungsi service (~20 baris) |
| **Mutasi gagal tapi data profil setengah tersimpan** | `RegisterWithProfile` | `func (s *UserService) RegisterWithProfile(` | `db.Transaction(func(tx` | Blok transaksi service (~35 baris) |
| **Query lambat karena N+1 relasi roles** | `FindUserWithRoles` | `func (r *UserRepository) FindUserWithRoles(` | `db.Preload("Roles")` | Blok repository query (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan endpoint atau kasus masalah pada tabel di atas.
2. Dapatkan `Signature Anchor` fungsi target.
3. Buka **HANYA rentang kurung kurawal fungsi tersebut** di `user_handler.go` atau file service terkait.
4. **DILARANG membaca keseluruhan berkas.**
