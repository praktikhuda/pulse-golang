# Susunan Modul Bisnis: Translator

- **Target File:** `modules/relay/translator.go` (~298 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `modules/relay/translator.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi generateRandomHex mengalami kendala logika atau error saat dieksekusi** | `generateRandomHex` | `func generateRandomHex(n int) string` | Blok kurung kurawal fungsi `generateRandomHex` (~20 baris) |
| **Fungsi OpenAIToAntigravity mengalami kendala logika atau error saat dieksekusi** | `OpenAIToAntigravity` | `func OpenAIToAntigravity(req *OpenAIC...` | Blok kurung kurawal fungsi `OpenAIToAntigravity` (~20 baris) |
| **Fungsi AntigravityToOpenAI mengalami kendala logika atau error saat dieksekusi** | `AntigravityToOpenAI` | `func AntigravityToOpenAI(resp *Antigr...` | Blok kurung kurawal fungsi `AntigravityToOpenAI` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `modules/relay/translator.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
