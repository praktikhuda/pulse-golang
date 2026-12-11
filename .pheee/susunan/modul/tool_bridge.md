# Susunan Modul Bisnis: Tool Bridge

- **Target File:** `modules/relay/tool_bridge.go` (~265 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/tool_bridge.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi BuildToolSystemPrompt mengalami kendala logika atau error saat dieksekusi** | `BuildToolSystemPrompt` | `func BuildToolSystemPrompt(tools []Op...` | Blok kurung kurawal fungsi `BuildToolSystemPrompt` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `ParseToolCallsFromText` | `func ParseToolCallsFromText(content s...` | Blok kurung kurawal fungsi `ParseToolCallsFromText` (~20 baris) |
| **Pencarian lambat / kata kunci tidak memfilter hasil** | `NewToolStreamFilter` | `func NewToolStreamFilter() *ToolStrea...` | Blok kurung kurawal fungsi `NewToolStreamFilter` (~20 baris) |
| **Fungsi Feed mengalami kendala logika atau error saat dieksekusi** | `Feed` | `func (f *ToolStreamFilter) Feed(delta...` | Blok kurung kurawal fungsi `Feed` (~20 baris) |
| **Fungsi Flush mengalami kendala logika atau error saat dieksekusi** | `Flush` | `func (f *ToolStreamFilter) Flush(onCo...` | Blok kurung kurawal fungsi `Flush` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `HasToolCalls` | `func (f *ToolStreamFilter) HasToolCal...` | Blok kurung kurawal fungsi `HasToolCalls` (~20 baris) |
| **Data tidak muncul / response kosong / query timeout** | `ToolCalls` | `func (f *ToolStreamFilter) ToolCalls(...` | Blok kurung kurawal fungsi `ToolCalls` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/tool_bridge.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
