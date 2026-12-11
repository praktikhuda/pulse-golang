# Susunan Komponen / Layanan: Validator

- **Target File:** `helper/validator.go` (~92 baris)
- **Tanggung Jawab:** Menyediakan fungsionalitas dan logika bisnis pada berkas `helper/validator.go`.
- **Peta Fungsi:** Diekstrak otomatis oleh `scan-susunan` untuk mendukung Surgical Read Protocol.

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- |
| **Fungsi NewValidator mengalami kendala logika atau error saat dieksekusi** | `NewValidator` | `func NewValidator() *Validator` | Blok kurung kurawal fungsi `NewValidator` (~20 baris) |
| **Fungsi Required mengalami kendala logika atau error saat dieksekusi** | `Required` | `func (v *Validator) Required(field, v...` | Blok kurung kurawal fungsi `Required` (~20 baris) |
| **Fungsi Email mengalami kendala logika atau error saat dieksekusi** | `Email` | `func (v *Validator) Email(field, valu...` | Blok kurung kurawal fungsi `Email` (~20 baris) |
| **Fungsi MinLength mengalami kendala logika atau error saat dieksekusi** | `MinLength` | `func (v *Validator) MinLength(field, ...` | Blok kurung kurawal fungsi `MinLength` (~20 baris) |
| **Fungsi MinNumber mengalami kendala logika atau error saat dieksekusi** | `MinNumber` | `func (v *Validator) MinNumber(field s...` | Blok kurung kurawal fungsi `MinNumber` (~20 baris) |
| **Fungsi HasErrors mengalami kendala logika atau error saat dieksekusi** | `HasErrors` | `func (v *Validator) HasErrors() bool` | Blok kurung kurawal fungsi `HasErrors` (~20 baris) |
| **Fungsi ErrorString mengalami kendala logika atau error saat dieksekusi** | `ErrorString` | `func (v *Validator) ErrorString() string` | Blok kurung kurawal fungsi `ErrorString` (~20 baris) |
| **Fungsi Errors mengalami kendala logika atau error saat dieksekusi** | `Errors` | `func (v *Validator) Errors() []Valida...` | Blok kurung kurawal fungsi `Errors` (~20 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Temukan baris fitur atau gejala masalah pada tabel navigasi di atas.
2. Dapatkan `Signature Anchor`.
3. Buka **HANYA rentang kurung kurawal { ... } dari fungsi target** di `helper/validator.go`.
4. **DILARANG membaca keseluruhan berkas kode secara utuh** demi efisiensi token dan akurasi implementasi.
