# Susunan Komponen / Layanan: Response

- **Target File:** `pkg/response/response.go` (~111 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `pkg/response/response.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi Success mengalami kendala logika atau error saat dieksekusi** | `Success` | `func Success(c fiber.Ctx, data any, m...` | Blok kurung kurawal fungsi `Success` (~20 baris) |
| **Validasi gagal / data baru tidak tersimpan ke database** | `Created` | `func Created(c fiber.Ctx, data any, m...` | Blok kurung kurawal fungsi `Created` (~20 baris) |
| **Ganti nomor halaman pagination macet** | `Paginated` | `func Paginated(c fiber.Ctx, data any,...` | Blok kurung kurawal fungsi `Paginated` (~20 baris) |
| **Fungsi CustomError mengalami kendala logika atau error saat dieksekusi** | `CustomError` | `func CustomError(c fiber.Ctx, statusC...` | Blok kurung kurawal fungsi `CustomError` (~20 baris) |
| **Fungsi BadRequest mengalami kendala logika atau error saat dieksekusi** | `BadRequest` | `func BadRequest(c fiber.Ctx, message ...` | Blok kurung kurawal fungsi `BadRequest` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `Unauthorized` | `func Unauthorized(c fiber.Ctx, messag...` | Blok kurung kurawal fungsi `Unauthorized` (~20 baris) |
| **Fungsi Forbidden mengalami kendala logika atau error saat dieksekusi** | `Forbidden` | `func Forbidden(c fiber.Ctx, message ....` | Blok kurung kurawal fungsi `Forbidden` (~20 baris) |
| **Fungsi NotFound mengalami kendala logika atau error saat dieksekusi** | `NotFound` | `func NotFound(c fiber.Ctx, message .....` | Blok kurung kurawal fungsi `NotFound` (~20 baris) |
| **Fungsi InternalError mengalami kendala logika atau error saat dieksekusi** | `InternalError` | `func InternalError(c fiber.Ctx, messa...` | Blok kurung kurawal fungsi `InternalError` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `pkg/response/response.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
