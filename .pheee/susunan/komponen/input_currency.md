# Susunan Komponen Global: InputCurrency

- **Target File:** `app/components/ui/InputCurrency.vue` (~100 baris)
- **Tanggung Jawab:** Input khusus format mata uang (Rupiah `1.500.000`) dengan sanitasi otomatis (hanya digit angka), mengeluarkan nilai murni `number` ke `v-model` payload API backend, dan styling responsif.
- **Props Utama:** `modelValue: Number`, `label: String`, `placeholder: String`, `prefix: String`, `error: String`, `disabled: Boolean`, `min: Number`, `max: Number`
- **Emits:** `@update:modelValue`, `@blur`, `@focus`

---

### 🗺️ Peta Navigasi Fitur & Kasus Masalah (Action-to-Function Table)

| Fitur / Gejala Masalah | Fungsi Target | Signature Anchor | State / Props Terkait | Yang Perlu Dibaca Agen |
| :--- | :--- | :--- | :--- | :--- |
| **Nilai ter-emit berformat string bukan number murni** | `handleInput` emit | `emit('update:modelValue', numValue)` | `numValue`, `digitsOnly` | Blok fungsi `handleInput` (~20 baris) |
| **Karakter huruf/simbol lolos ke dalam input** | `digitsOnly` regex sanitasi | `raw.replace(/\D/g, '')` | Sanitasi input | Blok regex pembersih non-digit (~10 baris) |
| **Format titik ribuan tidak muncul saat edit nilai lama** | `formatDisplay` | `const formatDisplay =` | `Intl.NumberFormat` | Blok fungsi formatter (~15 baris) |
| **Batas maksimal/minimal angka terlampaui** | Min/Max clamping | `if (numValue > props.max)` | `props.min`, `props.max` | Blok logika min/max (~10 baris) |

---

### 🎯 Prosedur Surgical Read Agen:
1. Buka HANYA blok fungsi target menggunakan Signature Anchor di `InputCurrency.vue`.
2. Dilarang membaca satu file penuh.
