# Susunan Komponen / Layanan: Image

- **Target File:** `helper/image.go` (~43 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `helper/image.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi IsImageMimeType mengalami kendala logika atau error saat dieksekusi** | `IsImageMimeType` | `func IsImageMimeType(mime string) bool` | Blok kurung kurawal fungsi `IsImageMimeType` (~20 baris) |
| **Fungsi ProcessImageVariants mengalami kendala logika atau error saat dieksekusi** | `ProcessImageVariants` | `func ProcessImageVariants(inputBytes ...` | Blok kurung kurawal fungsi `ProcessImageVariants` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `helper/image.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
