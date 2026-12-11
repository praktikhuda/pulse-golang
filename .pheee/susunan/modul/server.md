# Susunan Modul Bisnis: Server

- **Target File:** `modules/relay/server.go` (~1329 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/server.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi NewRelayServer mengalami kendala logika atau error saat dieksekusi** | `NewRelayServer` | `func NewRelayServer(cm *ConfigManager...` | Blok kurung kurawal fungsi `NewRelayServer` (~20 baris) |
| **Endpoint mengembalikan status 404 atau 500** | `RegisterRoutes` | `func (s *RelayServer) RegisterRoutes(...` | Blok kurung kurawal fungsi `RegisterRoutes` (~20 baris) |
| **Endpoint mengembalikan status 404 atau 500** | `handleRoot` | `func (s *RelayServer) handleRoot(w ht...` | Blok kurung kurawal fungsi `handleRoot` (~20 baris) |
| **Fungsi handleHealth mengalami kendala logika atau error saat dieksekusi** | `handleHealth` | `func (s *RelayServer) handleHealth(w ...` | Blok kurung kurawal fungsi `handleHealth` (~20 baris) |
| **Fungsi handleModels mengalami kendala logika atau error saat dieksekusi** | `handleModels` | `func (s *RelayServer) handleModels(w ...` | Blok kurung kurawal fungsi `handleModels` (~20 baris) |
| **Fungsi handleChatCompletions mengalami kendala logika atau error saat dieksekusi** | `handleChatCompletions` | `func (s *RelayServer) handleChatCompl...` | Blok kurung kurawal fungsi `handleChatCompletions` (~20 baris) |
| **Fungsi handleOpenAINonStreaming mengalami kendala logika atau error saat dieksekusi** | `handleOpenAINonStreaming` | `func (s *RelayServer) handleOpenAINon...` | Blok kurung kurawal fungsi `handleOpenAINonStreaming` (~20 baris) |
| **Fungsi handleOpenAIStreaming mengalami kendala logika atau error saat dieksekusi** | `handleOpenAIStreaming` | `func (s *RelayServer) handleOpenAIStr...` | Blok kurung kurawal fungsi `handleOpenAIStreaming` (~20 baris) |
| **Fungsi handleGroqNonStreaming mengalami kendala logika atau error saat dieksekusi** | `handleGroqNonStreaming` | `func (s *RelayServer) handleGroqNonSt...` | Blok kurung kurawal fungsi `handleGroqNonStreaming` (~20 baris) |
| **Fungsi handleGroqStreaming mengalami kendala logika atau error saat dieksekusi** | `handleGroqStreaming` | `func (s *RelayServer) handleGroqStrea...` | Blok kurung kurawal fungsi `handleGroqStreaming` (~20 baris) |
| **Fungsi handleCodexNonStreaming mengalami kendala logika atau error saat dieksekusi** | `handleCodexNonStreaming` | `func (s *RelayServer) handleCodexNonS...` | Blok kurung kurawal fungsi `handleCodexNonStreaming` (~20 baris) |
| **Fungsi sendStreamChunk mengalami kendala logika atau error saat dieksekusi** | `sendStreamChunk` | `func sendStreamChunk(w http.ResponseW...` | Blok kurung kurawal fungsi `sendStreamChunk` (~20 baris) |
| **Fungsi handleCodexStreaming mengalami kendala logika atau error saat dieksekusi** | `handleCodexStreaming` | `func (s *RelayServer) handleCodexStre...` | Blok kurung kurawal fungsi `handleCodexStreaming` (~20 baris) |
| **Fungsi handleKiroNonStreaming mengalami kendala logika atau error saat dieksekusi** | `handleKiroNonStreaming` | `func (s *RelayServer) handleKiroNonSt...` | Blok kurung kurawal fungsi `handleKiroNonStreaming` (~20 baris) |
| **Fungsi handleKiroStreaming mengalami kendala logika atau error saat dieksekusi** | `handleKiroStreaming` | `func (s *RelayServer) handleKiroStrea...` | Blok kurung kurawal fungsi `handleKiroStreaming` (~20 baris) |
| **Fungsi handleNonStreaming mengalami kendala logika atau error saat dieksekusi** | `handleNonStreaming` | `func (s *RelayServer) handleNonStream...` | Blok kurung kurawal fungsi `handleNonStreaming` (~20 baris) |
| **Fungsi handleStreaming mengalami kendala logika atau error saat dieksekusi** | `handleStreaming` | `func (s *RelayServer) handleStreaming...` | Blok kurung kurawal fungsi `handleStreaming` (~20 baris) |
| **Fungsi recordLog mengalami kendala logika atau error saat dieksekusi** | `recordLog` | `func (s *RelayServer) recordLog(r *ht...` | Blok kurung kurawal fungsi `recordLog` (~20 baris) |
| **Autentikasi gagal / token kedaluwarsa / sesi tidak tersimpan** | `estimateTokens` | `func estimateTokens(chatReq *OpenAICh...` | Blok kurung kurawal fungsi `estimateTokens` (~20 baris) |
| **Fungsi writeError mengalami kendala logika atau error saat dieksekusi** | `writeError` | `func (s *RelayServer) writeError(w ht...` | Blok kurung kurawal fungsi `writeError` (~20 baris) |
| **Fungsi writeJSON mengalami kendala logika atau error saat dieksekusi** | `writeJSON` | `func (s *RelayServer) writeJSON(w htt...` | Blok kurung kurawal fungsi `writeJSON` (~20 baris) |
| **Fungsi handleApiStatsOverview mengalami kendala logika atau error saat dieksekusi** | `handleApiStatsOverview` | `func (s *RelayServer) handleApiStatsO...` | Blok kurung kurawal fungsi `handleApiStatsOverview` (~20 baris) |
| **Fungsi handleApiStatsUsage mengalami kendala logika atau error saat dieksekusi** | `handleApiStatsUsage` | `func (s *RelayServer) handleApiStatsU...` | Blok kurung kurawal fungsi `handleApiStatsUsage` (~20 baris) |
| **Fungsi handleApiStatsRecent mengalami kendala logika atau error saat dieksekusi** | `handleApiStatsRecent` | `func (s *RelayServer) handleApiStatsR...` | Blok kurung kurawal fungsi `handleApiStatsRecent` (~20 baris) |
| **Fungsi handleApiQuota mengalami kendala logika atau error saat dieksekusi** | `handleApiQuota` | `func (s *RelayServer) handleApiQuota(...` | Blok kurung kurawal fungsi `handleApiQuota` (~20 baris) |
| **Fungsi handleApiAccountToggle mengalami kendala logika atau error saat dieksekusi** | `handleApiAccountToggle` | `func (s *RelayServer) handleApiAccoun...` | Blok kurung kurawal fungsi `handleApiAccountToggle` (~20 baris) |
| **Gagal menghapus data / dependensi relasi mengunci** | `handleApiAccountDelete` | `func (s *RelayServer) handleApiAccoun...` | Blok kurung kurawal fungsi `handleApiAccountDelete` (~20 baris) |
| **Validasi gagal / data baru tidak tersimpan ke database** | `handleApiAccountAdd` | `func (s *RelayServer) handleApiAccoun...` | Blok kurung kurawal fungsi `handleApiAccountAdd` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/server.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
