# Susunan Modul Bisnis: Token Warmer

- **Target File:** `modules/relay/token_warmer.go` (~294 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/token_warmer.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `NewTokenWarmer` | `func NewTokenWarmer(cm *ConfigManager...` | Blok kurung kurawal fungsi `NewTokenWarmer` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `GetAccessToken` | `func (tw *TokenWarmer) GetAccessToken...` | Blok kurung kurawal fungsi `GetAccessToken` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `refreshAccountToken` | `func (tw *TokenWarmer) refreshAccount...` | Blok kurung kurawal fungsi `refreshAccountToken` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `WarmAll` | `func (tw *TokenWarmer) WarmAll()` | Blok kurung kurawal fungsi `WarmAll` (~20 baris) |
| **Fungsi StartBackgroundWarmer mengalami kendala logika atau error saat dieksekusi** | `StartBackgroundWarmer` | `func (tw *TokenWarmer) StartBackgroun...` | Blok kurung kurawal fungsi `StartBackgroundWarmer` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetStatus` | `func (tw *TokenWarmer) GetStatus() ma...` | Blok kurung kurawal fungsi `GetStatus` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/token_warmer.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
