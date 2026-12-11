# Susunan Modul Bisnis: Telemetry

- **Target File:** `modules/relay/telemetry.go` (~279 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/telemetry.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi NewTelemetryManager mengalami kendala logika atau error saat dieksekusi** | `NewTelemetryManager` | `func NewTelemetryManager() *Telemetry...` | Blok kurung kurawal fungsi `NewTelemetryManager` (~20 baris) |
| **Fungsi RecordRequest mengalami kendala logika atau error saat dieksekusi** | `RecordRequest` | `func (tm *TelemetryManager) RecordReq...` | Blok kurung kurawal fungsi `RecordRequest` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetOverview` | `func (tm *TelemetryManager) GetOvervi...` | Blok kurung kurawal fungsi `GetOverview` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetRecentLogs` | `func (tm *TelemetryManager) GetRecent...` | Blok kurung kurawal fungsi `GetRecentLogs` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetTimeSeries` | `func (tm *TelemetryManager) GetTimeSe...` | Blok kurung kurawal fungsi `GetTimeSeries` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `GetQuotaStatus` | `func (tm *TelemetryManager) GetQuotaS...` | Blok kurung kurawal fungsi `GetQuotaStatus` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/telemetry.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
