# Susunan Modul Bisnis: Routes

- **Target File:** `modules/relay/routes.go` (~78 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/routes.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi InitRelay mengalami kendala logika atau error saat dieksekusi** | `InitRelay` | `func InitRelay() *RelayServer` | Blok kurung kurawal fungsi `InitRelay` (~20 baris) |
| **Endpoint mengembalikan status 404 atau 500** | `RelayRoutes` | `func RelayRoutes(r fiber.Router)` | Blok kurung kurawal fungsi `RelayRoutes` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/routes.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
