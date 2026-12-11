# Susunan Modul Bisnis: Upstream

- **Target File:** `modules/relay/upstream.go` (~715 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/upstream.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi NewUpstreamClient mengalami kendala logika atau error saat dieksekusi** | `NewUpstreamClient` | `func NewUpstreamClient() *UpstreamClient` | Blok kurung kurawal fungsi `NewUpstreamClient` (~20 baris) |
| **Fungsi setAntigravityHeaders mengalami kendala logika atau error saat dieksekusi** | `setAntigravityHeaders` | `func (u *UpstreamClient) setAntigravi...` | Blok kurung kurawal fungsi `setAntigravityHeaders` (~20 baris) |
| **Fungsi GenerateContent mengalami kendala logika atau error saat dieksekusi** | `GenerateContent` | `func (u *UpstreamClient) GenerateCont...` | Blok kurung kurawal fungsi `GenerateContent` (~20 baris) |
| **Fungsi StreamGenerateContent mengalami kendala logika atau error saat dieksekusi** | `StreamGenerateContent` | `func (u *UpstreamClient) StreamGenera...` | Blok kurung kurawal fungsi `StreamGenerateContent` (~20 baris) |
| **Fungsi GenerateOpenAI mengalami kendala logika atau error saat dieksekusi** | `GenerateOpenAI` | `func (u *UpstreamClient) GenerateOpen...` | Blok kurung kurawal fungsi `GenerateOpenAI` (~20 baris) |
| **Fungsi StreamOpenAI mengalami kendala logika atau error saat dieksekusi** | `StreamOpenAI` | `func (u *UpstreamClient) StreamOpenAI...` | Blok kurung kurawal fungsi `StreamOpenAI` (~20 baris) |
| **Fungsi GenerateGroq mengalami kendala logika atau error saat dieksekusi** | `GenerateGroq` | `func (u *UpstreamClient) GenerateGroq...` | Blok kurung kurawal fungsi `GenerateGroq` (~20 baris) |
| **Fungsi StreamGroq mengalami kendala logika atau error saat dieksekusi** | `StreamGroq` | `func (u *UpstreamClient) StreamGroq(c...` | Blok kurung kurawal fungsi `StreamGroq` (~20 baris) |
| **Fungsi buildCodexPayload mengalami kendala logika atau error saat dieksekusi** | `buildCodexPayload` | `func buildCodexPayload(req *OpenAICha...` | Blok kurung kurawal fungsi `buildCodexPayload` (~20 baris) |
| **Fungsi StreamCodex mengalami kendala logika atau error saat dieksekusi** | `StreamCodex` | `func (u *UpstreamClient) StreamCodex(...` | Blok kurung kurawal fungsi `StreamCodex` (~20 baris) |
| **Fungsi GenerateCodex mengalami kendala logika atau error saat dieksekusi** | `GenerateCodex` | `func (u *UpstreamClient) GenerateCode...` | Blok kurung kurawal fungsi `GenerateCodex` (~20 baris) |
| **Fungsi encodeCBORString mengalami kendala logika atau error saat dieksekusi** | `encodeCBORString` | `func encodeCBORString(s string) []byte` | Blok kurung kurawal fungsi `encodeCBORString` (~20 baris) |
| **Fungsi encodeCBORMap mengalami kendala logika atau error saat dieksekusi** | `encodeCBORMap` | `func encodeCBORMap(pairs [][2][]byte)...` | Blok kurung kurawal fungsi `encodeCBORMap` (~20 baris) |
| **Fungsi encodeCBORArray mengalami kendala logika atau error saat dieksekusi** | `encodeCBORArray` | `func encodeCBORArray(items [][]byte) ...` | Blok kurung kurawal fungsi `encodeCBORArray` (~20 baris) |
| **Fungsi StreamKiro mengalami kendala logika atau error saat dieksekusi** | `StreamKiro` | `func (u *UpstreamClient) StreamKiro(c...` | Blok kurung kurawal fungsi `StreamKiro` (~20 baris) |
| **Fungsi GenerateKiro mengalami kendala logika atau error saat dieksekusi** | `GenerateKiro` | `func (u *UpstreamClient) GenerateKiro...` | Blok kurung kurawal fungsi `GenerateKiro` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/upstream.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
