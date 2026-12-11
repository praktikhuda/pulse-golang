# Susunan Modul Bisnis: Config

- **Target File:** `modules/relay/config.go` (~686 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/config.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Data tidak muncul / response kosong / query timeout** | `GetKode` | `func (a *AccountConfig) GetKode() string` | Blok kurung kurawal fungsi `GetKode` (~20 baris) |
| **Fungsi NewConfigManager mengalami kendala logika atau error saat dieksekusi** | `NewConfigManager` | `func NewConfigManager(filePath string...` | Blok kurung kurawal fungsi `NewConfigManager` (~20 baris) |
| **Fungsi defaultModelSynonyms mengalami kendala logika atau error saat dieksekusi** | `defaultModelSynonyms` | `func defaultModelSynonyms() map[strin...` | Blok kurung kurawal fungsi `defaultModelSynonyms` (~20 baris) |
| **Validasi gagal / data baru tidak tersimpan ke database** | `loadDotEnv` | `func loadDotEnv(paths ...string)` | Blok kurung kurawal fungsi `loadDotEnv` (~20 baris) |
| **Fungsi Load mengalami kendala logika atau error saat dieksekusi** | `Load` | `func (cm *ConfigManager) Load() error` | Blok kurung kurawal fungsi `Load` (~20 baris) |
| **Fungsi loadFromLocalJetski mengalami kendala logika atau error saat dieksekusi** | `loadFromLocalJetski` | `func (cm *ConfigManager) loadFromLoca...` | Blok kurung kurawal fungsi `loadFromLocalJetski` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetAccount` | `func (cm *ConfigManager) GetAccount(a...` | Blok kurung kurawal fungsi `GetAccount` (~20 baris) |
| **Fungsi SetAccountActive mengalami kendala logika atau error saat dieksekusi** | `SetAccountActive` | `func (cm *ConfigManager) SetAccountAc...` | Blok kurung kurawal fungsi `SetAccountActive` (~20 baris) |
| **Validasi gagal / data baru tidak tersimpan ke database** | `saveLocked` | `func (cm *ConfigManager) saveLocked()` | Blok kurung kurawal fungsi `saveLocked` (~20 baris) |
| **Validasi gagal / data baru tidak tersimpan ke database** | `AddAccount` | `func (cm *ConfigManager) AddAccount(a...` | Blok kurung kurawal fungsi `AddAccount` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetAllAccounts` | `func (cm *ConfigManager) GetAllAccoun...` | Blok kurung kurawal fungsi `GetAllAccounts` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetDefaultAccountID` | `func (cm *ConfigManager) GetDefaultAc...` | Blok kurung kurawal fungsi `GetDefaultAccountID` (~20 baris) |
| **Gagal menghapus data / dependensi relasi mengunci** | `DeleteAccount` | `func (cm *ConfigManager) DeleteAccoun...` | Blok kurung kurawal fungsi `DeleteAccount` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetAccountByProvider` | `func (cm *ConfigManager) GetAccountBy...` | Blok kurung kurawal fungsi `GetAccountByProvider` (~20 baris) |
| **Endpoint mengembalikan status 404 atau 500** | `RouteModel` | `func (cm *ConfigManager) RouteModel(r...` | Blok kurung kurawal fungsi `RouteModel` (~20 baris) |
| **Endpoint mengembalikan status 404 atau 500** | `RouteModelScoped` | `func (cm *ConfigManager) RouteModelSc...` | Blok kurung kurawal fungsi `RouteModelScoped` (~20 baris) |
| **Endpoint mengembalikan status 404 atau 500** | `ParseModelRoute` | `func (cm *ConfigManager) ParseModelRo...` | Blok kurung kurawal fungsi `ParseModelRoute` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/config.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
